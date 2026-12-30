package talos

import (
	"bytes"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/goccy/go-yaml"
)

// referenceRunfile points at the image name extracted from the GNOME Deployment.
var referenceRunfile string

// TestSeed checks the private, complete machine configuration passed to QEMU.
func TestSeed(t *testing.T) {
	path, err := runfiles.Rlocation(configDir + "config.yaml")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var want settings
	if err := yaml.Unmarshal(data, &want); err != nil {
		t.Fatal(err)
	}
	first := seedToken(t, want)
	if first == seedToken(t, want) {
		t.Fatal("two launches reused the same machine token")
	}
}

// seedToken checks one seed without reporting any generated credentials.
func seedToken(t *testing.T, want settings) string {
	t.Helper()
	seed := filepath.Join(t.TempDir(), "seed")
	address := netip.MustParseAddr("10.0.2.31")
	port, err := WriteSeed(t.Context(), seed, address)
	if err != nil {
		t.Fatal(err)
	}
	if port != want.APIPort {
		t.Fatal("forwarded API port must match the configured endpoint")
	}
	for name, mode := range map[string]os.FileMode{"": 0o700, "meta-data": 0o600, "network-config": 0o600, "user-data": 0o600} {
		info, err := os.Stat(filepath.Join(seed, name))
		if err != nil {
			t.Fatal(err)
		}
		if info.Mode().Perm() != mode {
			t.Errorf("seed/%s has mode %o, want %o", name, info.Mode().Perm(), mode)
		}
	}
	metadata, err := os.ReadFile(filepath.Join(seed, "meta-data"))
	var instance map[string]string
	if err != nil || yaml.Unmarshal(metadata, &instance) != nil || instance["instance-id"] != want.ClusterName {
		t.Fatal("missing NoCloud instance ID")
	}
	network, err := os.ReadFile(filepath.Join(seed, "network-config"))
	if err != nil {
		t.Fatal(err)
	}
	var net map[string]any
	if err := yaml.Unmarshal(network, &net); err != nil || !reflect.DeepEqual(net, want.Network) {
		t.Fatal("NoCloud network settings differ from the profile")
	}
	data, err := os.ReadFile(filepath.Join(seed, "user-data"))
	if err != nil {
		t.Fatal(err)
	}
	config := string(data)
	checkCredentials(t, seed, data)
	ref, err := runfiles.Rlocation(referenceRunfile)
	if err != nil {
		t.Fatal(err)
	}
	image, err := os.ReadFile(ref)
	if err != nil {
		t.Fatal(err)
	}
	registry, _, _ := strings.Cut(string(image), "/")
	if _, err := mirrorPort(data, registry); err != nil {
		t.Errorf("missing desktop mirror in generated seed: %v", err)
	}
	for _, rule := range []string{
		`SUBSYSTEM=="drm", KERNEL=="card[0-9]*", TAG+="seat", TAG+="master-of-seat"`,
		`SUBSYSTEM=="input", KERNEL=="input*", TAG+="seat"`,
	} {
		if !strings.Contains(config, rule) {
			t.Errorf("missing desktop rule %q", rule)
		}
	}
	endpoint := fmt.Sprintf("https://%s:%d", address, want.APIPort)
	checkCluster(t, data, want, endpoint)
	for _, setting := range []string{"type: controlplane", "kind: HostnameConfig", "kind: UserVolumeConfig", "volumeType: directory", want.InstallDisk} {
		if !strings.Contains(config, setting) {
			t.Errorf("generated configuration lacks %q", setting)
		}
	}
	if strings.Contains(config, "node-role.kubernetes.io/control-plane: NoSchedule") {
		t.Error("control plane still blocks application pods")
	}
	for line := range strings.SplitSeq(config, "\n") {
		if token, ok := strings.CutPrefix(strings.TrimSpace(line), "token: "); ok && token != "" {
			return token
		}
	}
	t.Fatal("no machine token in generated configuration")
	return ""
}

// TestMirrorPort selects the actual registry after all Talos patches were applied.
func TestMirrorPort(t *testing.T) {
	const seed = `kind: RegistryMirrorConfig
name: other.invalid
endpoints:
  - url: https://other.invalid:443
---
kind: RegistryMirrorConfig
name: test.invalid
endpoints:
  - url: http://10.0.2.2:35172
skipFallback: true
`
	if port, err := mirrorPort([]byte(seed), "test.invalid"); err != nil || port != "35172" {
		t.Fatalf("expected the matching guest mirror on its configured port, got %q, %v", port, err)
	}
	for _, invalid := range []string{
		strings.Replace(seed, "test.invalid", "absent.invalid", 1),
		strings.Replace(seed, "10.0.2.2", "10.0.2.3", 1),
		strings.Replace(seed, "true", "false", 1),
	} {
		if _, err := mirrorPort([]byte(invalid), "test.invalid"); err == nil {
			t.Error("accepted a missing or misdirected guest mirror")
		}
	}
}

// checkCredentials checks that only the host retains the matching client identity.
func checkCredentials(t *testing.T, seed string, data []byte) {
	t.Helper()
	entries, err := os.ReadDir(seed)
	if err != nil || len(entries) != 3 {
		t.Fatal("only NoCloud files may be visible to the guest")
	}
	path := filepath.Join(filepath.Dir(seed), "talosconfig")
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Fatal("expected a private host talosconfig")
	}
	credentials, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var admin struct {
		// Contexts maps cluster names to the generated client credentials.
		Contexts map[string]map[string]any `yaml:"contexts"`
	}
	if err := yaml.Unmarshal(credentials, &admin); err != nil || len(admin.Contexts) != 1 {
		t.Fatal("invalid host talosconfig")
	}
	for _, client := range admin.Contexts {
		ca, _ := client["ca"].(string)
		if ca == "" || !bytes.Contains(data, []byte(ca)) || client["crt"] == nil || client["key"] == nil {
			t.Fatal("client and machine must share a Talos identity")
		}
	}
}

// checkCluster compares the generated values independently of YAML quoting.
func checkCluster(t *testing.T, data []byte, want settings, endpoint string) {
	t.Helper()
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var machine, cluster, server bool
	for !machine || !cluster || !server {
		var doc struct {
			// Kind selects each Talos configuration document in the private seed.
			Kind string `yaml:"kind"`
			// Machine includes the guest's Talos API certificate settings.
			Machine struct {
				// CertSANs lists additional names for the Talos API.
				CertSANs []string `yaml:"certSANs"`
			} `yaml:"machine"`
			// ClusterName identifies this cluster.
			ClusterName string `yaml:"clusterName"`
			// Endpoint is the advertised Kubernetes API URL.
			Endpoint string `yaml:"endpoint"`
			// APIPort controls the server listener independently of the endpoint.
			APIPort uint16 `yaml:"apiPort"`
			// CertExtraSANs lists additional names for the Kubernetes API.
			CertExtraSANs []string `yaml:"certExtraSANs"`
		}
		if err := decoder.Decode(&doc); err != nil {
			t.Fatal("missing or unreadable cluster configuration in private seed")
		}
		switch doc.Kind {
		case "":
			machine = true
			if !slices.Contains(doc.Machine.CertSANs, "127.0.0.1") {
				t.Error("Talos API certificate lacks host loopback address")
			}
		case "KubeClusterConfig":
			cluster = true
			if doc.ClusterName != want.ClusterName || doc.Endpoint != endpoint {
				t.Error("cluster name or API endpoint differs from the profile")
			}
		case "KubeAPIServerConfig":
			server = true
			if doc.APIPort != want.APIPort || !slices.Contains(doc.CertExtraSANs, "127.0.0.1") {
				t.Error("Kubernetes API listener or certificate does not match the host forward")
			}
		}
	}
}

// TestInvalidSettings rejects incomplete or misspelled generator options.
func TestInvalidSettings(t *testing.T) {
	const valid = `clusterName: desktop
apiPort: 7443
installDisk: /dev/vda
clusterDiscovery: true
network: {version: 2}
patches: [extra.yaml, desktop.yaml]
`
	cfg, err := parseSettings([]byte(valid))
	if err != nil || strings.Join(cfg.Patches, ",") != "extra.yaml,desktop.yaml" {
		t.Fatalf("expected ordered patches, got %v, %v", cfg.Patches, err)
	}
	for _, input := range []string{
		"clusterName: desktop",
		strings.Replace(valid, "clusterDiscovery", "clusterDiscovry", 1),
		strings.Replace(valid, "7443", "0", 1),
		strings.Replace(valid, "7443", "65536", 1),
		strings.Replace(valid, "extra.yaml", "../outside.yaml", 1),
		strings.Replace(valid, "[extra.yaml, desktop.yaml]", "[]", 1),
	} {
		if _, err := parseSettings([]byte(input)); err == nil {
			t.Error("accepted invalid seed settings")
		}
	}
}

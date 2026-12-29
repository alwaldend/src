package talos

import (
	"bytes"
	"fmt"
	"net/netip"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/bazelbuild/rules_go/go/runfiles"
	"github.com/goccy/go-yaml"
)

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
	if err := WriteSeed(t.Context(), seed, address); err != nil {
		t.Fatal(err)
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
	for _, rule := range []string{
		`SUBSYSTEM=="drm", KERNEL=="card[0-9]*", TAG+="seat", TAG+="master-of-seat"`,
		`SUBSYSTEM=="input", KERNEL=="input*", TAG+="seat"`,
	} {
		if !strings.Contains(config, rule) {
			t.Errorf("missing desktop rule %q", rule)
		}
	}
	endpoint := fmt.Sprintf("https://%s:%d", address, want.APIPort)
	checkCluster(t, data, want.ClusterName, endpoint)
	for _, setting := range []string{"type: controlplane", "kind: HostnameConfig", want.InstallDisk} {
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

// checkCluster compares the generated values independently of YAML quoting.
func checkCluster(t *testing.T, data []byte, name, endpoint string) {
	t.Helper()
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	for {
		var doc struct {
			// Kind selects the Kubernetes cluster document in the private seed.
			Kind string `yaml:"kind"`
			// ClusterName identifies this cluster.
			ClusterName string `yaml:"clusterName"`
			// Endpoint is the advertised Kubernetes API URL.
			Endpoint string `yaml:"endpoint"`
		}
		if err := decoder.Decode(&doc); err != nil {
			t.Fatal("missing or unreadable cluster configuration in private seed")
		}
		if doc.Kind == "KubeClusterConfig" {
			if doc.ClusterName != name || doc.Endpoint != endpoint {
				t.Error("cluster name or API endpoint differs from the profile")
			}
			return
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

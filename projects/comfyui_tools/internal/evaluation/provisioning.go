package evaluation

import (
	"bytes"
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// evaluationUsername identifies the temporary Basic Auth login on each evaluation worker.
const evaluationUsername = "evaluation"

// compiledStartup holds instance inputs in memory through creation.
type compiledStartup struct {
	// password is transient and passed only to the authenticated CLI for this rental.
	password string
	// login is the bcrypt verifier delivered only over verified SSH.
	login string
	// options exposes only SSH, HTTPS and a public profile.
	options string
	// token is sent only to the verified SSH installer for gated profiles.
	token string
	// fingerprint identifies the exact installation inputs before credentials are added.
	fingerprint string
}

// prepareStartup compiles the canonical template without providers, plans or state.
func prepareStartup(ctx context.Context, options Options, profiles registry, name string, directory string, huggingface string) (result compiledStartup, resultErr error) {
	selected, found := profiles.Models[name]
	if !found || !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(name) {
		return compiledStartup{}, errors.New("invalid worker profile")
	}
	token := ""
	if selected.Gated && len(selected.Downloads) > 0 {
		if strings.TrimSpace(huggingface) == "" {
			return compiledStartup{}, errors.New("the selected profile requires a Hugging Face read token")
		}
		token = huggingface
	}
	// A retained worker must still match the local release inputs, even if a
	// developer edits a node before incrementing the image revision.
	inputs := map[string]string{"template": options.StartupTemplate}
	if selected.Requirements != "" {
		inputs["requirements"] = options.Requirements
	}
	for _, node := range selected.FirstPartyNodes {
		src, ok := profiles.FirstPartyNodes[node]
		if !ok || src.Source == "" || options.NodeSources == "" {
			return compiledStartup{}, fmt.Errorf("missing first-party node %q", node)
		}
		for _, file := range []string{src.Source, src.WebScript} {
			if file == "" {
				continue
			}
			if !filepath.IsLocal(file) || filepath.Base(file) != file {
				return compiledStartup{}, fmt.Errorf("invalid node source %q", file)
			}
			inputs["nodes/"+file] = filepath.Join(options.NodeSources, file)
		}
	}
	files := make(map[string][]byte, len(inputs))
	for key, path := range inputs {
		data, err := os.ReadFile(path)
		if err != nil {
			return compiledStartup{}, fmt.Errorf("read worker input %q: %w", key, err)
		}
		files[key] = data
	}
	template := files["template"]
	publicInputs, err := json.Marshal(map[string]any{"image": profiles.Image, "tls": profiles.TLS, "profile": name, "definition": selected, "files": files})
	if err != nil {
		return compiledStartup{}, fmt.Errorf("encode installation fingerprint: %w", err)
	}
	fingerprint := fmt.Sprintf("%x", sha256.Sum256(publicInputs))
	var secret [24]byte
	if _, err := rand.Read(secret[:]); err != nil {
		return compiledStartup{}, fmt.Errorf("generate temporary evaluation login: %w", err)
	}
	password := hex.EncodeToString(secret[:])
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return compiledStartup{}, fmt.Errorf("hash proxy password: %w", err)
	}
	parameters, err := json.Marshal(map[string]string{"profile": name})
	if err != nil {
		return compiledStartup{}, fmt.Errorf("encode template parameters: %w", err)
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return compiledStartup{}, fmt.Errorf("create empty renderer directory: %w", err)
	}
	defer func() {
		if err := os.RemoveAll(directory); err != nil {
			resultErr = errors.Join(resultErr, fmt.Errorf("remove renderer directory: %w", err))
		}
	}()
	templatePath := filepath.Join(directory, "docker_options.tftpl")
	if err := os.WriteFile(templatePath, template, 0o600); err != nil {
		return compiledStartup{}, fmt.Errorf("write startup template snapshot: %w", err)
	}
	path, err := filepath.Abs(templatePath)
	if err != nil {
		return compiledStartup{}, fmt.Errorf("resolve startup template: %w", err)
	}
	quotedPath, _ := json.Marshal(path)
	expression := "base64encode(templatefile(" + string(quotedPath) + ", jsondecode(base64decode(\"" + base64.StdEncoding.EncodeToString(parameters) + "\"))))\n"
	child := processCommand(ctx, options.Terraform, "-chdir="+directory, "console", "-no-color")
	child.Env = workloadEnvironment()
	child.Stdin = strings.NewReader(expression)
	var output bytes.Buffer
	child.Stdout = &output
	child.Stderr = &bytes.Buffer{}
	if err := child.Run(); err != nil {
		return compiledStartup{}, fmt.Errorf("render startup template (secret-bearing diagnostics suppressed): %w", err)
	}
	var encoded string
	if err := json.Unmarshal(bytes.TrimSpace(output.Bytes()), &encoded); err != nil {
		return compiledStartup{}, fmt.Errorf("decode template renderer string: %w", err)
	}
	decoded, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil {
		return compiledStartup{}, fmt.Errorf("decode rendered startup: %w", err)
	}
	docker := strings.TrimSpace(string(decoded))
	if docker == "" || len(docker) > 16384 {
		return compiledStartup{}, errors.New("invalid worker Docker options")
	}
	return compiledStartup{options: docker, fingerprint: fingerprint, password: password, login: evaluationUsername + ":" + string(hash), token: token}, nil
}

// issuer describes the same short-lived IP certificate used by Terraform.
type issuer struct {
	// Backend is the server PKI mount.
	Backend string `json:"backend"`
	// Role grants issuance to the deployment identity.
	Role string `json:"role"`
	// CommonName is excluded from DNS SANs.
	CommonName string `json:"common_name"`
	// Seconds bounds the requested validity.
	Seconds int `json:"ttl_seconds"`
}

// runVault runs one Vault operation under a new AL-managed AppRole session.
// Only the bootstrap login and packaged runfiles are needed across operations.
func runVault(ctx context.Context, options Options, args ...string) ([]byte, error) {
	argv := []string{"run", "--config", options.VaultConfig, "--plugin_label", "vault_env=default_default", "--", options.Vault}
	cmd := processCommand(ctx, options.AL, append(argv, args...)...)
	cmd.Env = []string{}
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		switch name {
		case "HOME", "PATH", "TMPDIR", "RUNFILES_DIR", "RUNFILES_MANIFEST_FILE":
			cmd.Env = append(cmd.Env, entry)
		}
	}
	var output bytes.Buffer
	cmd.Stdout = &boundedOutput{buffer: &output, remaining: 65536}
	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("run component Vault command: %w", err)
	}
	return output.Bytes(), nil
}

// issuePath is the exact PKI endpoint checked before allocation and used after network assignment.
func (i issuer) issuePath() string { return i.Backend + "/issue/" + i.Role }

// checkAccess fails before paying for a rental when the operator cannot issue its certificate.
func (i issuer) checkAccess(ctx context.Context, options Options) error {
	output, err := runVault(ctx, options, "token", "capabilities", "-format=json", i.issuePath())
	if err != nil {
		return fmt.Errorf("query issuer capabilities: %w", err)
	}
	var capabilities []string
	if err := json.Unmarshal(output, &capabilities); err != nil {
		return fmt.Errorf("decode issuer capabilities: %w", err)
	}
	if !slices.Contains(capabilities, "update") {
		return errors.New("component session lacks permission to issue rental certificates")
	}
	return nil
}

// deliver keeps the private key in memory and out of requests, journals and child diagnostics.
func (i issuer) deliver(ctx context.Context, options Options, host string, port int64, startup compiledStartup) error {
	output, err := runVault(ctx, options, "write", "-format=json", i.issuePath(),
		"common_name="+i.CommonName, "exclude_cn_from_sans=true", "ip_sans="+host, "ttl="+strconv.Itoa(i.Seconds)+"s")
	if err != nil {
		return fmt.Errorf("request rental certificate: %w", err)
	}
	var response struct {
		// Data is the Vault PKI issuance response.
		Data struct {
			// Certificate is the server leaf.
			Certificate string `json:"certificate"`
			// IssuingCA supplies the intermediate certificate.
			IssuingCA string `json:"issuing_ca"`
			// PrivateKey is carried only to the verified rental.
			PrivateKey string `json:"private_key"`
			// Login is added locally after issuance.
			Login string `json:"login"`
			// Token authorizes a gated model download.
			Token string `json:"token,omitempty"`
		} `json:"data"`
	}
	if err := json.Unmarshal(output, &response); err != nil || response.Data.Certificate == "" || response.Data.PrivateKey == "" || response.Data.IssuingCA == "" {
		return errors.New("incomplete Vault certificate response")
	}
	response.Data.Login = startup.login
	response.Data.Token = startup.token
	bundle, err := json.Marshal(response.Data)
	if err != nil {
		return fmt.Errorf("encode TLS delivery: %w", err)
	}
	var environment []string
	for _, entry := range os.Environ() {
		name, _, _ := strings.Cut(entry, "=")
		switch name {
		case "HOME", "PATH", "SSH_AUTH_SOCK":
			environment = append(environment, entry)
		}
	}
	// A new rental may still be starting sshd or waiting for the operator's
	// verified host pin. Retry transport failures only, within the boot deadline.
	for {
		installer := processCommand(ctx, "/bin/bash", options.TLSInstaller)
		installer.Env = append(environment, "RENTAL_HOST="+host, "RENTAL_PORT="+strconv.FormatInt(port, 10), "TLS_BUNDLE="+string(bundle))
		err := installer.Run()
		if err == nil {
			return nil
		}
		var failure *exec.ExitError
		if !errors.As(err, &failure) || failure.ExitCode() != 255 {
			return fmt.Errorf("install rental certificate over verified SSH: %w", err)
		}
		if err := pause(ctx, 5*time.Second); err != nil {
			return fmt.Errorf("wait for verified rental SSH access: %w", err)
		}
	}
}

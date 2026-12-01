package evaluation

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	vastclient "git.alwaldend.com/alwaldend/src/internal/vastai_sdk/pkg/client"
)

// compiledStartup holds instance inputs in memory through creation.
type compiledStartup struct {
	// command is the bounded onstart script containing the runtime login.
	command string
	// manifest transports only packaged sources and public installation settings.
	manifest string
	// fingerprint identifies the exact installation inputs before credentials are added.
	fingerprint string
}

// prepareStartup compiles the canonical template without providers, plans or state.
func prepareStartup(ctx context.Context, options Options, profiles registry, model model, directory string, login credentials) (result compiledStartup, resultErr error) {
	password := login.password
	username := login.username
	if !regexp.MustCompile(`^[A-Za-z0-9_-]{1,32}$`).MatchString(username) || !regexp.MustCompile(`^[A-Za-z0-9]{32,64}$`).MatchString(password) {
		return compiledStartup{}, errors.New("evaluation requires the component's Vault-injected HTTPS username/password")
	}
	var runtime map[string]any
	if err := readJSON(options.RuntimeDefaults, &runtime); err != nil {
		return compiledStartup{}, fmt.Errorf("read shared runtime declaration: %w", err)
	}
	directories, ok := runtime["model_directories"].(map[string]any)
	if !ok {
		return compiledStartup{}, errors.New("runtime declaration omits model directories")
	}
	if model.CheckpointDirectory != "" {
		directories["checkpoint"] = model.CheckpointDirectory
	}
	downloads := []map[string]string{}
	for _, filename := range model.Downloads {
		entry, found := profiles.Downloads[filename]
		destination, valid := directories[entry.Kind].(string)
		u, err := url.Parse(entry.URL)
		if !found || !valid || err != nil || u.Scheme != "https" || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || filepath.Base(filename) != filename || filename == "." || filename == ".." || strings.ContainsAny(filename, "'\r\n\\") || !strings.HasPrefix(destination, "models/") || strings.Contains(destination, "..") {
			return compiledStartup{}, fmt.Errorf("model asset %q has an invalid publisher or destination", filename)
		}
		downloads = append(downloads, map[string]string{"url": entry.URL, "dest": fmt.Sprint(runtime["model_root"]) + "/" + destination + "/" + filename})
	}
	repositories := []map[string]string{}
	var enabled []string
	names := append([]string{}, model.Nodes...)
	sort.Strings(names)
	for _, name := range names {
		node, found := profiles.Nodes[name]
		if !found || !regexp.MustCompile(`^[A-Za-z0-9][A-Za-z0-9_-]*$`).MatchString(name) || !regexp.MustCompile(`^https://github[.]com/[A-Za-z0-9_-]+/[A-Za-z0-9_.-]+$`).MatchString(node.URL) || !regexp.MustCompile(`^[0-9a-f]{40}$`).MatchString(node.Ref) {
			return compiledStartup{}, fmt.Errorf("node pack %q is not a valid approved registry entry", name)
		}
		repositories = append(repositories, map[string]string{"url": node.URL, "ref": node.Ref, "dest": "/workspace/ComfyUI/custom_nodes/" + name})
		enabled = append(enabled, name)
	}
	files := []map[string]string{}
	for _, name := range model.FirstPartyNodes {
		source, found := profiles.FirstPartyNodes[name]
		if !found || !regexp.MustCompile(`^[A-Za-z0-9_]+$`).MatchString(name) || !filepath.IsLocal(source.Source) || filepath.Base(source.Source) != source.Source || filepath.Ext(source.Source) != ".py" {
			return compiledStartup{}, fmt.Errorf("invalid first-party node registry entry %q", name)
		}
		if options.NodeSources == "" {
			return compiledStartup{}, errors.New("profile requires a directory of first-party node sources")
		}
		data, err := os.ReadFile(filepath.Join(options.NodeSources, source.Source))
		if err != nil {
			return compiledStartup{}, fmt.Errorf("read first-party node %q: %w", name, err)
		}
		files = append(files, map[string]string{"path": "/workspace/ComfyUI/custom_nodes/" + name + "/__init__.py", "content": string(data), "permissions": "0600"})
		enabled = append(enabled, name)
	}
	packages := []map[string]any{}
	if model.Requirements != "" {
		data, err := os.ReadFile(options.Requirements)
		if err != nil {
			return compiledStartup{}, fmt.Errorf("read approved node requirements: %w", err)
		}
		files = append(files, map[string]string{"path": "/etc/imagegen-python-requirements.txt", "content": string(data), "permissions": "0600"})
		packages = append(packages, map[string]any{"venv": "/venv/main", "requirements": []string{"/etc/imagegen-python-requirements.txt"}, "args": "--require-hashes --no-deps"})
	}
	sort.Strings(enabled)
	if len(enabled) > 0 {
		runtime["arguments"] = fmt.Sprint(runtime["arguments"]) + " --whitelist-custom-nodes " + strings.Join(enabled, " ")
	}
	manifest, err := json.Marshal(map[string]any{"version": 1, "downloads": downloads, "git_repos": repositories, "write_files": files, "pip_packages": packages})
	if err != nil {
		return compiledStartup{}, fmt.Errorf("encode native provisioner manifest: %w", err)
	}
	template, err := os.ReadFile(options.StartupTemplate)
	if err != nil {
		return compiledStartup{}, fmt.Errorf("read startup template: %w", err)
	}
	// Hash only installation inputs, before adding any credential values.
	publicInputs, err := json.Marshal(map[string]any{"version": 1, "template": string(template), "runtime": runtime, "model_manifest": string(manifest)})
	if err != nil {
		return compiledStartup{}, fmt.Errorf("encode installation fingerprint: %w", err)
	}
	fingerprint := fmt.Sprintf("%x", sha256.Sum256(publicInputs))
	parameters, err := json.Marshal(map[string]any{"environment_manifest_sha256": fmt.Sprintf("%x", sha256.Sum256(manifest)), "model_manifest": "", "hf_token_b64": base64.StdEncoding.EncodeToString([]byte(login.huggingface)), "runtime": runtime, "runtime_files": map[string]string{}, "exposed": true, "web_username": username, "web_password": password})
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
	templatePath := filepath.Join(directory, "startup.sh.tftpl")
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
	command, err := vastclient.StartupCommand(string(decoded), true)
	if err != nil {
		return compiledStartup{}, fmt.Errorf("encode compiled startup: %w", err)
	}
	// Keep the public model manifest in one Docker environment assignment. The
	// provider bounds the startup arguments at 32768 bytes, below Linux's
	// single-argument and environment-string limit. Account for the option syntax.
	var compressed bytes.Buffer
	writer := gzip.NewWriter(&compressed)
	if _, err := writer.Write(manifest); err != nil {
		return compiledStartup{}, fmt.Errorf("compress public provisioning manifest: %w", err)
	}
	if err := writer.Close(); err != nil {
		return compiledStartup{}, fmt.Errorf("finish public provisioning manifest: %w", err)
	}
	result = compiledStartup{command: command, manifest: base64.StdEncoding.EncodeToString(compressed.Bytes()), fingerprint: fingerprint}
	if len(result.command)+len(result.dockerOptions()) > 32768 {
		return compiledStartup{}, errors.New("encoded startup and Docker options exceed 32768 bytes")
	}
	return result, nil
}

// dockerOptions publishes HTTPS and transfers the public manifest in a per-instance variable.
func (s compiledStartup) dockerOptions() string {
	return "-p 7860:7860 -e IMAGEGEN_MANIFEST_GZIP=" + s.manifest
}

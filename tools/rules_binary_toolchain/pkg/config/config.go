package config

// Document is the configuration shared with the Bazel module extension.
type Document struct {
	// Toolchains selects one active version per name.
	Toolchains []Toolchain `json:"toolchains"`
	// Archives includes current and historical platform records.
	Archives []Archive `json:"archives"`
}

// Toolchain selects a version of a named tool.
type Toolchain struct {
	// Name identifies this declaration.
	Name string `json:"name"`
	// Version selects the archives exposed by Bazel.
	Version string `json:"version"`
}

// Archive describes one platform distribution of a toolchain.
type Archive struct {
	// ToolchainName identifies the owning declaration.
	ToolchainName string `json:"toolchain_name"`
	// ToolchainVersion identifies the archived version.
	ToolchainVersion string `json:"toolchain_version"`
	// ArchiveName identifies the distribution within that version.
	ArchiveName string `json:"archive_name"`
	// Binaries describes the executables the archive supplies.
	Binaries []Binary `json:"binaries,omitzero"`
	// Actions describes ordered Bazel repository operations and their keyword arguments.
	Actions []Action `json:"actions,omitzero"`
	// Toolchain controls registration of the generated targets.
	Toolchain *Constraints `json:"toolchain,omitempty"`
}

// Action holds keyword arguments for a Bazel repository operation.
type Action struct {
	// Download fetches a file.
	Download map[string]any `json:"download,omitzero"`
	// DownloadAndExtract fetches and unpacks an archive.
	DownloadAndExtract map[string]any `json:"download_and_extract,omitzero"`
	// Extract unpacks a local archive.
	Extract map[string]any `json:"extract,omitzero"`
	// Execute runs a command when Bazel materializes the repository.
	Execute map[string]any `json:"execute,omitzero"`
}

// Binary identifies an executable and its runtime files within an archive.
type Binary struct {
	// Name names the executable target.
	Name string `json:"name"`
	// Path locates the executable in the archive.
	Path string `json:"path"`
	// RuntimeFiles lists globs included in the executable's runfiles.
	RuntimeFiles []string `json:"runtime_files,omitzero"`
}

// Constraints supplies optional attributes to Bazel's generated targets.
type Constraints struct {
	// ExecCompatibleWith selects compatible execution platforms.
	ExecCompatibleWith []string `json:"exec_compatible_with,omitzero"`
	// Visibility lists packages allowed to use the targets.
	Visibility []string `json:"visibility,omitzero"`
}

// Selection is the machine-readable summary of an active selection.
type Selection struct {
	// ID is the original lock name, independently of any registration alias.
	ID string `json:"id"`
	// Version is the selected toolchain version.
	Version string `json:"version"`
	// Archives lists distributions matching that version.
	Archives []string `json:"archives"`
}

// Inspection is the result of the editor's inspect and validate commands.
type Inspection struct {
	// InputSHA256 identifies the exact bytes read by the editor.
	InputSHA256 string `json:"inputSha256"`
	// Toolchains lists the active toolchain selections in name order.
	Toolchains []Selection `json:"toolchains"`
}

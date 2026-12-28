package resources

import (
	"context"
	"errors"
	"fmt"
	"net/netip"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/boolplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/float64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"

	vastclient "git.alwaldend.com/alwaldend/src/internal/vastai_sdk/pkg/client"
	"git.alwaldend.com/alwaldend/src/projects/vastai_terraform_provider/internal/providerdata"
)

const (
	// runtypeArgs preserves the container entrypoint.
	runtypeArgs = "args"
	// runtypeSSH selects the default SSH launch mode.
	runtypeSSH = "ssh"
	// runtypeSSHProxy selects SSH access through the proxy.
	runtypeSSHProxy = "ssh_proxy"
	// runtypeSSHDirect selects direct SSH access.
	runtypeSSHDirect = "ssh_direct"
	// runtypeJupyter selects the default Jupyter launch mode.
	runtypeJupyter = "jupyter"
	// runtypeJupyterProxy selects Jupyter access through the proxy.
	runtypeJupyterProxy = "jupyter_proxy"
	// runtypeJupyterDirect selects direct Jupyter access.
	runtypeJupyterDirect = "jupyter_direct"
	// apiRuntypeSSHDirect is the legacy direct-SSH API spelling.
	apiRuntypeSSHDirect = "ssh_direc"
	// apiRuntypeJupyterDirect is the legacy direct-Jupyter API spelling.
	apiRuntypeJupyterDirect = "jupyter_direc"
	// instanceStateRunning is the requested running power state.
	instanceStateRunning = "running"
	// instanceStateStopped is the requested stopped power state.
	instanceStateStopped = "stopped"
	// maximumInstanceLabelLength bounds an instance label in Unicode characters.
	maximumInstanceLabelLength = 1024
)

// supportedRuntypes owns the canonical launch modes used by validation and schema descriptions.
var supportedRuntypes = [...]string{
	runtypeArgs,
	runtypeSSH, runtypeSSHProxy, runtypeSSHDirect,
	runtypeJupyter, runtypeJupyterProxy, runtypeJupyterDirect,
}

// instanceResource owns Terraform lifecycle callbacks for a Vast.ai rental.
type instanceResource struct {
	// providerData contains shared dependencies supplied by provider configuration.
	providerData *providerdata.Data
}

// instanceModel maps supported rental configuration and observed connection data.
type instanceModel struct {
	// TemplateHashID selects optional template defaults only at creation.
	TemplateHashID types.String `tfsdk:"template_hash_id"`
	// ID is the decimal contract ID.
	ID types.String `tfsdk:"id"`
	// OfferID is the marketplace offer used at creation, unavailable on import.
	OfferID types.Int64 `tfsdk:"offer_id"`
	// Image selects the Docker image.
	Image types.String `tfsdk:"image"`
	// DiskGB is the disk allocation in GB.
	DiskGB types.Float64 `tfsdk:"disk_gb"`
	// Label is the mutable rental label.
	Label types.String `tfsdk:"label"`
	// State is the desired power state, separate from observed Status.
	State types.String `tfsdk:"state"`
	// Runtype is the creation-only container launch mode.
	Runtype types.String `tfsdk:"runtype"`
	// DockerOptions contains creation-only environment and publishing overrides.
	DockerOptions types.String `tfsdk:"docker_options"`
	// MappedPorts contains observed TCP/UDP bindings keyed by container port/protocol.
	MappedPorts types.Map `tfsdk:"mapped_ports"`
	// Onstart is the creation-only startup command.
	Onstart types.String `tfsdk:"onstart"`
	// CompressOnstart opts into gzip transport for images with the required shell utilities.
	CompressOnstart types.Bool `tfsdk:"compress_onstart"`
	// WaitForIP requests a bounded wait at creation.
	WaitForIP types.Bool `tfsdk:"wait_for_ip"`
	// WaitForPort optionally requires a published container port.
	WaitForPort types.String `tfsdk:"wait_for_port"`
	// WaitForPorts requires all listed mappings in the same observation.
	WaitForPorts types.Set `tfsdk:"wait_for_ports"`
	// WaitTimeoutSeconds limits network discovery after contract acceptance.
	WaitTimeoutSeconds types.Int64 `tfsdk:"wait_timeout_seconds"`
	// Status is the last observed container status.
	Status types.String `tfsdk:"actual_status"`
	// SSHHost is the last observed SSH endpoint.
	SSHHost types.String `tfsdk:"ssh_host"`
	// SSHPort is the last observed SSH port.
	SSHPort types.Int64 `tfsdk:"ssh_port"`
	// PublicIP is the last observed public address.
	PublicIP types.String `tfsdk:"public_ip"`
}

// Metadata identifies the resource under the provider's prefix.
func (r *instanceResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_instance"
}

// Schema declares creation-only inputs, mutable intent, and observed outputs.
func (r *instanceResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{
		Description: "An on-demand Vast.ai GPU instance. Apply records acceptance and optionally waits for connection details. Refresh observes subsequent changes.",
		Attributes: map[string]schema.Attribute{
			"template_hash_id": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: "Optional 32-character template hash. Creation-only; image and launch settings override template defaults, while template environment and ports are inherited.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(
					func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						// Older image-only state has no selector; the empty default is equivalent.
						resp.RequiresReplace = !(req.StateValue.IsNull() && req.PlanValue.ValueString() == "")
					},
					"Changes to a nonempty template selector replace the instance.",
					"Changes to a nonempty template selector replace the instance.",
				)},
			},
			"id": schema.StringAttribute{
				Computed:      true,
				Description:   "Decimal instance contract ID.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()},
			},
			"offer_id": schema.Int64Attribute{
				Optional:      true,
				Description:   "Positive marketplace offer ID required for creation and replacement. Ignore offer_id changes to retain a contract when the search returns no offers.",
				PlanModifiers: []planmodifier.Int64{int64planmodifier.RequiresReplace()},
			},
			"image": schema.StringAttribute{
				Required:      true,
				Description:   "Docker image to launch. Changing it replaces the instance.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"disk_gb": schema.Float64Attribute{
				Required:      true,
				Description:   "Positive local disk allocation in GB. Changing it replaces the instance.",
				PlanModifiers: []planmodifier.Float64{float64planmodifier.RequiresReplace()},
			},
			"label": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(""),
				Description: fmt.Sprintf("Mutable instance label, up to %d characters.", maximumInstanceLabelLength),
			},
			"state": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Default:     stringdefault.StaticString(instanceStateRunning),
				Description: fmt.Sprintf("Desired power state: %s or %s. Stopped instances still incur storage charges.", instanceStateRunning, instanceStateStopped),
			},
			"runtype": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Default:       stringdefault.StaticString(runtypeSSH),
				Description:   "Creation-only launch mode: " + strings.Join(supportedRuntypes[:], ", ") + ".",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"docker_options": schema.StringAttribute{
				Optional:    true,
				Computed:    true,
				Sensitive:   true,
				Default:     stringdefault.StaticString(""),
				Description: "Creation-only Docker environment and port options. Merged with template defaults; sensitive but stored in state. API-returned environment is never read.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplaceIf(
					func(_ context.Context, req planmodifier.StringRequest, resp *stringplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !(req.StateValue.IsNull() && req.PlanValue.ValueString() == "")
					}, "Changed Docker options replace the instance.", "Changed Docker options replace the instance.")},
			},
			"mapped_ports": schema.MapAttribute{
				Computed:    true,
				ElementType: types.Int64Type,
				Description: "Observed host ports keyed by container port/protocol, for example 7860/tcp; null before refresh. Distinct host ports for one container port are rejected.",
			},
			"onstart": schema.StringAttribute{
				Optional:      true,
				Computed:      true,
				Sensitive:     true,
				Default:       stringdefault.StaticString(""),
				Description:   "Creation-only startup command. Sensitive in CLI output; still stored in Terraform state.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"compress_onstart": schema.BoolAttribute{
				Optional:    true,
				Computed:    true,
				Default:     booldefault.StaticBool(false),
				Description: "Compress startup when smaller. Requires /bin/bash, base64, gzip and mktemp in the image. Creation-only; the original sensitive script remains in state.",
				PlanModifiers: []planmodifier.Bool{boolplanmodifier.RequiresReplaceIf(
					func(_ context.Context, req planmodifier.BoolRequest, resp *boolplanmodifier.RequiresReplaceIfFuncResponse) {
						resp.RequiresReplace = !(req.StateValue.IsNull() && !req.PlanValue.ValueBool())
					}, "Changed startup compression replaces the instance.", "Changed startup compression replaces the instance.")},
			},
			"actual_status": schema.StringAttribute{
				Computed:    true,
				Description: "Observed container status; null before refresh or while unavailable.",
			},
			"ssh_host": schema.StringAttribute{
				Computed:    true,
				Description: "SSH host; null until reported by the API.",
			},
			"ssh_port": schema.Int64Attribute{
				Computed:    true,
				Description: "SSH port; null until reported by the API.",
			},
			"wait_for_ip": schema.BoolAttribute{
				Optional:    true,
				Description: "On create wait for a public IP and, for SSH launch modes, SSH coordinates. Defaults to false.",
			},
			"wait_for_port": schema.StringAttribute{
				Optional:    true,
				Description: "Additionally require a mapped port such as 7860/tcp when wait_for_ip is enabled.",
			},
			"wait_for_ports": schema.SetAttribute{
				Optional:    true,
				ElementType: types.StringType,
				Description: "Require every listed mapping, for example 22/tcp and 7860/tcp, when wait_for_ip is enabled.",
			},
			"wait_timeout_seconds": schema.Int64Attribute{
				Optional:    true,
				Description: "Network observation timeout in seconds (1–3600, default 600). A timeout preserves the accepted contract.",
			},
			"public_ip": schema.StringAttribute{
				Computed:    true,
				Description: "Public IP address; null until reported by the API.",
			},
		},
	}
}

// Configure receives the configured provider client.
func (r *instanceResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.providerData = providerdata.From(req.ProviderData, &resp.Diagnostics)
}

// networkPorts combines the original single-port option with additional mappings.
func (data instanceModel) networkPorts() []string {
	var ports []string
	if !data.WaitForPort.IsNull() && !data.WaitForPort.IsUnknown() {
		ports = append(ports, data.WaitForPort.ValueString())
	}
	for _, element := range data.WaitForPorts.Elements() {
		if !element.IsUnknown() {
			ports = append(ports, element.(types.String).ValueString())
		}
	}
	return ports
}

// validateInstance rejects known invalid parameters before any API operation.
func validateInstance(data instanceModel) diag.Diagnostics {
	var diagnostics diag.Diagnostics
	if !data.TemplateHashID.IsUnknown() && !data.TemplateHashID.IsNull() && data.TemplateHashID.ValueString() != "" && !regexp.MustCompile(`^[0-9a-f]{32}$`).MatchString(data.TemplateHashID.ValueString()) {
		diagnostics.AddAttributeError(path.Root("template_hash_id"), "Invalid template hash", "template_hash_id must be empty or a 32-character lowercase hexadecimal template hash.")
	}
	if !data.OfferID.IsUnknown() && !data.OfferID.IsNull() && data.OfferID.ValueInt64() <= 0 {
		diagnostics.AddAttributeError(path.Root("offer_id"), "Invalid offer ID", "offer_id must be a positive integer.")
	}
	if !data.Image.IsUnknown() && !data.Image.IsNull() && strings.TrimSpace(data.Image.ValueString()) == "" {
		diagnostics.AddAttributeError(path.Root("image"), "Invalid image", "image must not be empty.")
	}
	if !data.DiskGB.IsUnknown() && !data.DiskGB.IsNull() && data.DiskGB.ValueFloat64() <= 0 {
		diagnostics.AddAttributeError(path.Root("disk_gb"), "Invalid disk allocation", "disk_gb must be positive.")
	}
	if !data.Label.IsUnknown() && utf8.RuneCountInString(data.Label.ValueString()) > maximumInstanceLabelLength {
		diagnostics.AddAttributeError(path.Root("label"), "Invalid label", fmt.Sprintf("label must be at most %d characters.", maximumInstanceLabelLength))
	}
	if !data.State.IsUnknown() && !data.State.IsNull() && data.State.ValueString() != instanceStateRunning && data.State.ValueString() != instanceStateStopped {
		diagnostics.AddAttributeError(path.Root("state"), "Invalid power state", fmt.Sprintf("state must be %s or %s.", instanceStateRunning, instanceStateStopped))
	}
	if !data.Runtype.IsUnknown() && !data.Runtype.IsNull() && !slices.Contains(supportedRuntypes[:], data.Runtype.ValueString()) {
		diagnostics.AddAttributeError(path.Root("runtype"), "Invalid launch mode", fmt.Sprintf("Use one of: %s.", strings.Join(supportedRuntypes[:], ", ")))
	}
	if seconds := data.WaitTimeoutSeconds; !seconds.IsNull() && !seconds.IsUnknown() && (seconds.ValueInt64() < 1 || seconds.ValueInt64() > 3600) {
		diagnostics.AddAttributeError(path.Root("wait_timeout_seconds"), "Invalid wait timeout", "Choose between 1 and 3600 seconds.")
	}
	for _, port := range data.networkPorts() {
		number, protocol, _ := strings.Cut(port, "/")
		n, err := strconv.ParseUint(number, 10, 16)
		if err != nil || n == 0 || strconv.FormatUint(n, 10) != number || (protocol != "tcp" && protocol != "udp") || (!data.WaitForIP.IsUnknown() && !data.WaitForIP.ValueBool()) {
			diagnostics.AddError("Invalid network wait", "Enable wait_for_ip and specify mappings such as 7860/tcp.")
		}
	}
	if !data.Onstart.IsUnknown() && !data.CompressOnstart.IsUnknown() {
		if _, err := instanceStartupCommand(data.Onstart.ValueString(), data.CompressOnstart.ValueBool()); err != nil {
			diagnostics.AddAttributeError(path.Root("onstart"), "Invalid startup command", err.Error())
		}
	}
	return diagnostics
}

// instanceStartupCommand delegates the shared bounded transport encoding.
func instanceStartupCommand(script string, compress bool) (string, error) {
	command, err := vastclient.StartupCommand(script, compress)
	if err != nil {
		return "", fmt.Errorf("encode instance startup: %w", err)
	}
	return command, nil
}

// ValidateConfig reports invalid known values during Terraform validation and planning.
func (r *instanceResource) ValidateConfig(ctx context.Context, req resource.ValidateConfigRequest, resp *resource.ValidateConfigResponse) {
	var data instanceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &data)...)
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(validateInstance(data)...)
	}
}

// ModifyPlan checks the effective offer after Terraform applies ignore_changes.
// A replacement gets a second planning pass with no prior instance.
func (r *instanceResource) ModifyPlan(ctx context.Context, req resource.ModifyPlanRequest, resp *resource.ModifyPlanResponse) {
	if req.Plan.Raw.IsNull() || !req.State.Raw.IsNull() {
		return
	}
	var id types.Int64
	resp.Diagnostics.Append(req.Plan.GetAttribute(ctx, path.Root("offer_id"), &id)...)
	if !resp.Diagnostics.HasError() && (id.IsNull() || id.IsUnknown()) {
		resp.Diagnostics.AddAttributeError(path.Root("offer_id"), "No eligible offer", "Select an available offer before creating or replacing the instance.")
	}
}

// Create records the accepted contract before making any further remote requests.
func (r *instanceResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var data instanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(validateInstance(data)...)
	if data.OfferID.IsNull() || data.OfferID.IsUnknown() {
		resp.Diagnostics.AddError("Missing offer ID", "Plan an eligible offer before creating an instance.")
	}
	if resp.Diagnostics.HasError() {
		return
	}
	startup, err := instanceStartupCommand(data.Onstart.ValueString(), data.CompressOnstart.ValueBool())
	if err != nil {
		resp.Diagnostics.AddAttributeError(path.Root("onstart"), "Invalid startup command", err.Error())
		return
	}
	id, err := r.providerData.Client.Create(ctx, data.OfferID.ValueInt64(), vastclient.CreateInput{TemplateHashID: data.TemplateHashID.ValueString(), Image: data.Image.ValueString(), Disk: data.DiskGB.ValueFloat64(), Label: data.Label.ValueString(), State: data.State.ValueString(), Runtype: data.Runtype.ValueString(), Onstart: startup, DockerOptions: data.DockerOptions.ValueString()})
	if err != nil {
		resp.Diagnostics.AddError("Cannot create instance", err.Error())
		return
	}
	data.ID = types.StringValue(strconv.FormatInt(id, 10))
	data.Status = types.StringNull()
	data.SSHHost = types.StringNull()
	data.SSHPort = types.Int64Null()
	data.PublicIP = types.StringNull()
	data.MappedPorts = types.MapNull(types.Int64Type)
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	if data.WaitForIP.ValueBool() && !resp.Diagnostics.HasError() {
		if err := r.waitForNetwork(ctx, id, &data); err != nil {
			// A create error would taint a paid contract and invite replacement.
			resp.Diagnostics.AddWarning("Rental network unavailable", fmt.Sprintf("Contract %d was accepted. %v. Refresh before retrying dependent operations.", id, err))
			return
		}
		resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
	}
}

// waitForNetwork observes only computed fields. Creation inputs must match the plan.
func (r *instanceResource) waitForNetwork(ctx context.Context, id int64, data *instanceModel) error {
	timeout := 10 * time.Minute
	if !data.WaitTimeoutSeconds.IsNull() {
		timeout = time.Duration(data.WaitTimeoutSeconds.ValueInt64()) * time.Second
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	ports := data.networkPorts()
	ticker := time.NewTicker(3 * time.Second)
	defer ticker.Stop()
	for {
		remote, err := r.providerData.Client.Get(ctx, id)
		if err != nil && !errors.Is(err, vastclient.ErrNotFound) {
			return fmt.Errorf("observe network: %w", err)
		}
		if err == nil && remote.PublicIP != nil {
			ip, parseErr := netip.ParseAddr(*remote.PublicIP)
			sshReady := !strings.HasPrefix(data.Runtype.ValueString(), "ssh") || (remote.SSHHost != nil && strings.TrimSpace(*remote.SSHHost) != "" && remote.SSHPort != nil && *remote.SSHPort > 0 && *remote.SSHPort <= 65535)
			if parseErr == nil && ip.IsGlobalUnicast() && !ip.IsPrivate() && sshReady {
				if err := observeNetwork(ctx, data, remote); err != nil {
					return err
				}
				mapped := data.MappedPorts.Elements()
				if !slices.ContainsFunc(ports, func(port string) bool { return mapped[port] == nil }) {
					return nil
				}
			}
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("waiting for connection details: %w", ctx.Err())
		case <-ticker.C:
		}
	}
}

// Read refreshes drift and removes state for HTTP 404 or an explicit null instance.
func (r *instanceResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var data instanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := resourceID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid instance ID", err.Error())
		return
	}
	remote, err := r.providerData.Client.Get(ctx, id)
	if errors.Is(err, vastclient.ErrNotFound) {
		resp.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		resp.Diagnostics.AddError("Cannot read instance", err.Error())
		return
	}
	if strings.TrimSpace(remote.Image) == "" {
		resp.Diagnostics.AddError("Incomplete instance response", "Vast.ai returned no valid image identifier. The previous instance state is retained.")
		return
	}
	if remote.Disk <= 0 {
		resp.Diagnostics.AddError("Incomplete instance response", "Vast.ai returned no positive disk allocation. The previous instance state is retained.")
		return
	}
	runtype, err := normalizeRuntype(remote.Runtype, data.Runtype.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Cannot read instance launch mode", err.Error())
		return
	}
	if err := observeNetwork(ctx, &data, remote); err != nil {
		resp.Diagnostics.AddError("Invalid port binding", err.Error())
		return
	}
	if data.DockerOptions.IsNull() {
		data.DockerOptions = types.StringValue("")
	}
	data.Image = types.StringValue(remote.Image)
	if data.TemplateHashID.IsNull() {
		data.TemplateHashID = types.StringValue("")
	}
	data.DiskGB = types.Float64Value(remote.Disk)
	data.Runtype = types.StringValue(runtype)
	data.Label = types.StringValue(remote.Label)
	data.State = types.StringValue(remote.State)
	if remote.Onstart != nil {
		startup, err := instanceStartupCommand(data.Onstart.ValueString(), data.CompressOnstart.ValueBool())
		if data.Onstart.IsNull() || err != nil || startup != *remote.Onstart {
			data.Onstart = types.StringPointerValue(remote.Onstart)
		}
	} else if data.Onstart.IsNull() {
		data.Onstart = types.StringValue("")
	}
	if data.CompressOnstart.IsNull() {
		data.CompressOnstart = types.BoolValue(false)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// observeNetwork validates port mappings before publishing connection details.
func observeNetwork(ctx context.Context, data *instanceModel, remote *vastclient.Instance) error {
	bindings := map[string]int64{}
	for name, ports := range remote.Ports {
		if len(ports) == 0 {
			continue
		}
		port, err := vastclient.PublishedPort(ports)
		if err != nil {
			if errors.Is(err, vastclient.ErrAmbiguousPortBinding) {
				return fmt.Errorf("instance returned distinct host ports for a container port")
			}
			return fmt.Errorf("instance returned an invalid mapped host port")
		}
		bindings[name] = port
	}
	mapped, diagnostics := types.MapValueFrom(ctx, types.Int64Type, bindings)
	if diagnostics.HasError() {
		return fmt.Errorf("cannot represent mapped ports")
	}
	data.MappedPorts = mapped
	data.Status = types.StringPointerValue(remote.Status)
	data.SSHHost = types.StringPointerValue(remote.SSHHost)
	data.SSHPort = types.Int64PointerValue(remote.SSHPort)
	data.PublicIP = types.StringPointerValue(remote.PublicIP)
	return nil
}

// normalizeRuntype retains compatible state or selects a supported import mode.
// Jupyter modes take precedence over their accompanying SSH access modes.
func normalizeRuntype(value, prior string) (string, error) {
	modes := map[string]bool{}
	for _, mode := range strings.Fields(value) {
		switch mode {
		case apiRuntypeSSHDirect:
			mode = runtypeSSHDirect
		case apiRuntypeJupyterDirect:
			mode = runtypeJupyterDirect
		}
		if !slices.Contains(supportedRuntypes[:], mode) {
			return "", errors.New("instance response contains an unsupported launch mode")
		}
		modes[mode] = true
	}
	if modes[runtypeArgs] {
		if len(modes) != 1 {
			return "", errors.New("instance response mixes entrypoint and managed launch modes")
		}
		return runtypeArgs, nil
	}
	if len(modes) == 0 {
		return "", errors.New("instance response omitted its launch mode")
	}
	candidates := []string{runtypeSSH, runtypeSSHDirect, runtypeSSHProxy}
	if modes[runtypeJupyter] || modes[runtypeJupyterDirect] || modes[runtypeJupyterProxy] {
		candidates = []string{runtypeJupyter, runtypeJupyterDirect, runtypeJupyterProxy}
	}
	if prior == candidates[0] {
		return prior, nil
	}
	for _, mode := range candidates {
		if prior == mode && modes[mode] {
			return prior, nil
		}
	}
	for _, mode := range candidates {
		if modes[mode] {
			return mode, nil
		}
	}
	return "", errors.New("instance response omitted a supported launch mode")
}

// Update submits mutable intent while preserving last-observed connection fields.
func (r *instanceResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var data, prior instanceModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &data)...)
	resp.Diagnostics.Append(req.State.Get(ctx, &prior)...)
	resp.Diagnostics.Append(validateInstance(data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := resourceID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid instance ID", err.Error())
		return
	}
	if !data.Label.Equal(prior.Label) || !data.State.Equal(prior.State) {
		if err := r.providerData.Client.Update(ctx, id, data.Label.ValueString(), data.State.ValueString()); err != nil {
			resp.Diagnostics.AddError("Cannot update instance", err.Error())
			return
		}
	}
	data.Status, data.SSHHost, data.SSHPort, data.PublicIP, data.MappedPorts = prior.Status, prior.SSHHost, prior.SSHPort, prior.PublicIP, prior.MappedPorts
	resp.Diagnostics.Append(resp.State.Set(ctx, &data)...)
}

// Delete treats an already absent instance as successful destruction.
func (r *instanceResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var data instanceModel
	resp.Diagnostics.Append(req.State.Get(ctx, &data)...)
	if resp.Diagnostics.HasError() {
		return
	}
	id, err := resourceID(data.ID.ValueString())
	if err != nil {
		resp.Diagnostics.AddError("Invalid instance ID", err.Error())
		return
	}
	if err := r.providerData.Client.Delete(ctx, id); err != nil && !errors.Is(err, vastclient.ErrNotFound) {
		resp.Diagnostics.AddError("Cannot destroy instance", err.Error())
	}
}

// ImportState validates a contract ID; Read hydrates the available API attributes.
func (r *instanceResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if _, err := resourceID(req.ID); err != nil {
		resp.Diagnostics.AddError("Invalid import ID", err.Error())
		return
	}
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

// NewInstance constructs an unconfigured instance resource for provider registration.
func NewInstance() resource.Resource {
	return &instanceResource{}
}

package provider

import (
	"context"
	"os"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/provider"
	"github.com/hashicorp/terraform-plugin-framework/provider/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

type mlflowProvider struct {
	version string
}

// New constructs the provider factory used by Terraform's plugin server.
func New(version string) func() provider.Provider {
	return func() provider.Provider { return &mlflowProvider{version: version} }
}

func (p *mlflowProvider) Metadata(_ context.Context, _ provider.MetadataRequest, response *provider.MetadataResponse) {
	response.TypeName = "mlflow"
	response.Version = p.version
}

func (p *mlflowProvider) Schema(_ context.Context, _ provider.SchemaRequest, response *provider.SchemaResponse) {
	response.Schema = schema.Schema{Attributes: map[string]schema.Attribute{
		"tracking_uri": schema.StringAttribute{
			Optional: true, Description: "Tracking server URL. Defaults to MLFLOW_TRACKING_URI.",
		},
	}}
}

func (p *mlflowProvider) Configure(ctx context.Context, request provider.ConfigureRequest, response *provider.ConfigureResponse) {
	var config struct {
		TrackingURI types.String `tfsdk:"tracking_uri"`
	}
	response.Diagnostics.Append(request.Config.Get(ctx, &config)...)
	if response.Diagnostics.HasError() {
		return
	}
	if config.TrackingURI.IsUnknown() {
		response.Diagnostics.AddError("Unknown tracking URI", "Set the tracking URI before planning MLflow resources.")
		return
	}
	address := config.TrackingURI.ValueString()
	if config.TrackingURI.IsNull() {
		address = os.Getenv("MLFLOW_TRACKING_URI")
	}
	client, err := newClient(address)
	if err != nil {
		response.Diagnostics.AddError("Invalid MLflow provider configuration", err.Error())
		return
	}
	response.ResourceData = client
}

func (p *mlflowProvider) Resources(context.Context) []func() resource.Resource {
	return []func() resource.Resource{newConnection, newModel, newEndpoint}
}

func (p *mlflowProvider) DataSources(context.Context) []func() datasource.DataSource {
	return nil
}

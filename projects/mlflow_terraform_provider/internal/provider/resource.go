package provider

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/tfsdk"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

// gatewayResource implements the common lifecycle for the three MLflow collections.
type gatewayResource struct {
	suffix, collection, envelope, idField string
	attributes                            map[string]schema.Attribute
	fields                                map[string]string // Terraform attribute to MLflow field
	client                                *gatewayClient
}

func (r *gatewayResource) Metadata(_ context.Context, request resource.MetadataRequest, response *resource.MetadataResponse) {
	response.TypeName = request.ProviderTypeName + r.suffix
}

func (r *gatewayResource) Schema(_ context.Context, _ resource.SchemaRequest, response *resource.SchemaResponse) {
	attributes := map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
	}
	for name, attribute := range r.attributes {
		attributes[name] = attribute
	}
	response.Schema = schema.Schema{Attributes: attributes}
}

func (r *gatewayResource) Configure(_ context.Context, request resource.ConfigureRequest, response *resource.ConfigureResponse) {
	if request.ProviderData == nil {
		return
	}
	client, ok := request.ProviderData.(*gatewayClient)
	if !ok {
		response.Diagnostics.AddError("Invalid provider data", "Expected an MLflow API client.")
		return
	}
	r.client = client
}

func (r *gatewayResource) ImportState(ctx context.Context, request resource.ImportStateRequest, response *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), request, response)
}

type attributeReader interface {
	GetAttribute(context.Context, path.Path, any) diag.Diagnostics
}

func readString(ctx context.Context, source attributeReader, field string, diagnostics *diag.Diagnostics) string {
	var value types.String
	diagnostics.Append(source.GetAttribute(ctx, path.Root(field), &value)...)
	return value.ValueString()
}

func (r *gatewayResource) save(ctx context.Context, action, id string, plan tfsdk.Plan, config tfsdk.Config, state *tfsdk.State, diagnostics *diag.Diagnostics) {
	payload := make(map[string]any)
	for attribute, field := range r.fields {
		value := readString(ctx, plan, attribute, diagnostics)
		if value == "" {
			diagnostics.AddAttributeError(path.Root(attribute), "Missing value", "Provide a nonempty value.")
		}
		payload[field] = value
	}

	switch r.envelope {
	case "secret":
		key := readString(ctx, config, "api_key_wo", diagnostics)
		if key == "" {
			diagnostics.AddAttributeError(path.Root("api_key_wo"), "Missing API key", "Supply an API key during creation or rotation.")
		}
		if action == "update" {
			payload = make(map[string]any)
		}
		payload["secret_value"] = map[string]string{"api_key": key}
	case "endpoint":
		payload["model_configs"] = []endpointModel{{
			ModelID: readString(ctx, plan, "model_id", diagnostics), Linkage: "PRIMARY", Weight: 1,
		}}
		delete(payload, "model_definition_id")
		var tracking types.Bool
		diagnostics.Append(config.GetAttribute(ctx, path.Root("usage_tracking"), &tracking)...)
		if !tracking.IsUnknown() && !tracking.IsNull() {
			payload["usage_tracking"] = tracking.ValueBool()
		} else if action == "create" {
			payload["usage_tracking"] = false
		}
	}
	if diagnostics.HasError() {
		return
	}
	if id != "" {
		payload[r.idField] = id
	}
	entity, err := r.request(ctx, http.MethodPost, action, id, payload)
	if err != nil {
		addOperationError(diagnostics, action, err)
		return
	}

	state.Raw = plan.Raw
	diagnostics.Append(state.SetAttribute(ctx, path.Root("id"), stringField(entity, r.idField))...)
	if r.envelope == "endpoint" {
		setUsageTracking(ctx, state, entity, diagnostics)
	}
}

func (r *gatewayResource) Create(ctx context.Context, request resource.CreateRequest, response *resource.CreateResponse) {
	r.save(ctx, "create", "", request.Plan, request.Config, &response.State, &response.Diagnostics)
}

func (r *gatewayResource) Read(ctx context.Context, request resource.ReadRequest, response *resource.ReadResponse) {
	id := readString(ctx, request.State, "id", &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	entity, err := r.request(ctx, http.MethodGet, "get", id, nil)
	if errors.Is(err, errMissing) {
		response.State.RemoveResource(ctx)
		return
	}
	if err != nil {
		addOperationError(&response.Diagnostics, "read", err)
		return
	}

	if r.envelope == "endpoint" {
		var models []endpointModel
		if json.Unmarshal(entity["model_mappings"], &models) != nil {
			addOperationError(&response.Diagnostics, "read", errors.New("invalid MLflow model mappings"))
			return
		}
		// An unsupported mapping is drift. A subsequent update replaces it with the configured primary model.
		modelID := ""
		if len(models) == 1 && models[0].Linkage == "PRIMARY" && models[0].Weight == 1 {
			modelID = models[0].ModelID
		}
		entity["model_definition_id"], _ = json.Marshal(modelID)
	}

	values := make(map[string]string, len(r.fields))
	for attribute, field := range r.fields {
		value := stringField(entity, field)
		if value == "" && field != "model_definition_id" {
			addOperationError(&response.Diagnostics, "read", fmt.Errorf("MLflow response is missing %s", field))
			return
		}
		values[attribute] = value
	}
	for attribute, value := range values {
		response.Diagnostics.Append(response.State.SetAttribute(ctx, path.Root(attribute), value)...)
	}
	if r.envelope == "endpoint" {
		setUsageTracking(ctx, &response.State, entity, &response.Diagnostics)
	}
}

func setUsageTracking(ctx context.Context, state *tfsdk.State, entity map[string]json.RawMessage, diagnostics *diag.Diagnostics) {
	var tracking *bool
	if json.Unmarshal(entity["usage_tracking"], &tracking) != nil || tracking == nil {
		diagnostics.AddError("Invalid MLflow gateway response", "The response did not include a valid usage tracking flag.")
		return
	}
	diagnostics.Append(state.SetAttribute(ctx, path.Root("usage_tracking"), *tracking)...)
}

func (r *gatewayResource) Update(ctx context.Context, request resource.UpdateRequest, response *resource.UpdateResponse) {
	id := readString(ctx, request.State, "id", &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	r.save(ctx, "update", id, request.Plan, request.Config, &response.State, &response.Diagnostics)
}

func (r *gatewayResource) Delete(ctx context.Context, request resource.DeleteRequest, response *resource.DeleteResponse) {
	id := readString(ctx, request.State, "id", &response.Diagnostics)
	if response.Diagnostics.HasError() {
		return
	}
	if r.client == nil || id == "" {
		addOperationError(&response.Diagnostics, "delete", errors.New("missing MLflow client or resource ID"))
		return
	}
	err := r.client.call(ctx, http.MethodDelete, r.collection, "delete", nil, map[string]string{r.idField: id}, nil)
	if err != nil && !errors.Is(err, errMissing) {
		addOperationError(&response.Diagnostics, "delete", err)
	}
}

func (r *gatewayResource) request(ctx context.Context, method, action, id string, payload any) (map[string]json.RawMessage, error) {
	if r.client == nil || (action != "create" && id == "") {
		return nil, errors.New("missing MLflow client or resource ID")
	}
	var query url.Values
	if method == http.MethodGet {
		query = url.Values{r.idField: {id}}
	}
	var response map[string]map[string]json.RawMessage
	if err := r.client.call(ctx, method, r.collection, action, query, payload, &response); err != nil {
		return nil, err
	}
	entity := response[r.envelope]
	actualID := stringField(entity, r.idField)
	if actualID == "" || (id != "" && actualID != id) {
		return nil, errors.New("MLflow response has a missing or mismatched resource ID")
	}
	return entity, nil
}

func stringField(entity map[string]json.RawMessage, field string) string {
	var value string
	_ = json.Unmarshal(entity[field], &value)
	return value
}

func addOperationError(diagnostics *diag.Diagnostics, operation string, err error) {
	detail := err.Error()
	if operation == "create" {
		detail += ". If MLflow completed the operation, import the resource by ID before retrying."
	}
	diagnostics.AddError("MLflow gateway "+operation+" failed", detail)
}

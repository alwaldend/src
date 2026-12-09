package provider

import (
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
)

type endpointModel struct {
	ModelID string  `json:"model_definition_id"`
	Linkage string  `json:"linkage_type"`
	Weight  float32 `json:"weight"`
}

func newConnection() resource.Resource {
	return &gatewayResource{
		suffix: "_gateway_connection", collection: "secrets", envelope: "secret", idField: "secret_id",
		fields: map[string]string{"name": "secret_name", "llm_provider": "provider"},
		attributes: map[string]schema.Attribute{
			"name": schema.StringAttribute{
				Required: true, Description: "Unique connection name.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"llm_provider": schema.StringAttribute{
				Required: true, Description: "MLflow identifier of the LLM provider.",
				PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()},
			},
			"api_key_wo": schema.StringAttribute{
				Required: true, Sensitive: true, WriteOnly: true,
				Description: "Provider API key for creation or rotation.",
			},
			"api_key_revision": schema.Int64Attribute{
				Required: true, Description: "Change this revision to rotate the API key in place.",
			},
		},
	}
}

func newModel() resource.Resource {
	return &gatewayResource{
		suffix: "_gateway_model", collection: "model-definitions", envelope: "model_definition", idField: "model_definition_id",
		fields: map[string]string{"name": "name", "llm_provider": "provider", "model_name": "model_name", "connection_id": "secret_id"},
		attributes: map[string]schema.Attribute{
			"name":          schema.StringAttribute{Required: true, Description: "Unique MLflow model definition name."},
			"llm_provider":  schema.StringAttribute{Required: true, Description: "MLflow identifier of the LLM provider."},
			"model_name":    schema.StringAttribute{Required: true, Description: "Provider-specific model identifier."},
			"connection_id": schema.StringAttribute{Required: true, Description: "MLflow connection ID."},
		},
	}
}

func newEndpoint() resource.Resource {
	return &gatewayResource{
		suffix: "_gateway_endpoint", collection: "endpoints", envelope: "endpoint", idField: "endpoint_id",
		fields: map[string]string{"name": "name", "model_id": "model_definition_id"},
		attributes: map[string]schema.Attribute{
			"name":     schema.StringAttribute{Required: true, Description: "Endpoint name used by callers."},
			"model_id": schema.StringAttribute{Required: true, Description: "MLflow model definition ID for the primary model."},
			"usage_tracking": schema.BoolAttribute{
				Optional: true, Computed: true,
				Description: "Record requests as traces in MLflow. When omitted, defaults to false on creation and preserves the server setting on updates.",
			},
		},
	}
}

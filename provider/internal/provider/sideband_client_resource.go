package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*sidebandClientResource)(nil)
	_ resource.ResourceWithConfigure   = (*sidebandClientResource)(nil)
	_ resource.ResourceWithImportState = (*sidebandClientResource)(nil)
)

type sidebandClientResource struct{ client *client.Client }

type sidebandClientModel struct {
	ID                types.String `tfsdk:"id"`
	Name              types.String `tfsdk:"name"`
	Description       types.String `tfsdk:"description"`
	ClientCredentials types.String `tfsdk:"client_credentials"`
}

type sidebandClientAPIModel struct {
	ID                json.RawMessage `json:"id,omitempty"`
	Name              string          `json:"name"`
	Description       string          `json:"description,omitempty"`
	ClientCredentials json.RawMessage `json:"clientCredentials"`
}

func NewSidebandClientResource() resource.Resource { return &sidebandClientResource{} }

func (r *sidebandClientResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_sideband_client"
}

func (r *sidebandClientResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess sideband client.", Attributes: map[string]schema.Attribute{
		"id":                 schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":               schema.StringAttribute{Required: true},
		"description":        schema.StringAttribute{Optional: true},
		"client_credentials": schema.StringAttribute{Required: true, Sensitive: true, MarkdownDescription: "Sideband client credentials encoded as a JSON array."},
	}}
}

func (r *sidebandClientResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *sidebandClientResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sidebandClientModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result sidebandClientAPIModel
	if err := r.client.Create(ctx, "sidebandClients", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "sideband client", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *sidebandClientResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sidebandClientModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result sidebandClientAPIModel
	if err := r.client.Read(ctx, "sidebandClients", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("sideband client", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *sidebandClientResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan sidebandClientModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result sidebandClientAPIModel
	if err := r.client.Update(ctx, "sidebandClients", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "sideband client", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *sidebandClientResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sidebandClientModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "sidebandClients", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "sideband client", err)...)
	}
}

func (r *sidebandClientResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m sidebandClientModel) toAPI(diagnostics *diag.Diagnostics) sidebandClientAPIModel {
	return sidebandClientAPIModel{Name: m.Name.ValueString(), Description: m.Description.ValueString(), ClientCredentials: sidebandJSONValue(m.ClientCredentials.ValueString(), diagnostics)}
}

func (m *sidebandClientModel) fromAPI(api sidebandClientAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Description = types.StringValue(api.Description)
	if len(api.ClientCredentials) > 0 && string(api.ClientCredentials) != "null" {
		m.ClientCredentials = types.StringValue(string(api.ClientCredentials))
	}
}

func sidebandJSONValue(value string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		diagnostics.AddError("Invalid sideband client credentials", "client_credentials must contain JSON")
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid sideband client credentials", "client_credentials must contain valid JSON: "+err.Error())
		return nil
	}
	if _, ok := decoded.([]any); !ok {
		diagnostics.AddError("Invalid sideband client credentials", "client_credentials must contain a JSON array")
		return nil
	}
	return json.RawMessage(value)
}

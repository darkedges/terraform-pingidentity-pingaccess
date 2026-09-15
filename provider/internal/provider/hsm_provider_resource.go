package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*hsmProviderResource)(nil)
	_ resource.ResourceWithConfigure   = (*hsmProviderResource)(nil)
	_ resource.ResourceWithImportState = (*hsmProviderResource)(nil)
)

type hsmProviderResource struct{ client *client.Client }
type hsmProviderModel struct {
	ID            types.String `tfsdk:"id"`
	ClassName     types.String `tfsdk:"class_name"`
	Name          types.String `tfsdk:"name"`
	Configuration types.String `tfsdk:"configuration"`
}
type hsmProviderAPIModel struct {
	ID            json.RawMessage `json:"id,omitempty"`
	ClassName     string          `json:"className"`
	Name          string          `json:"name"`
	Configuration map[string]any  `json:"configuration"`
}

func NewHSMProviderResource() resource.Resource { return &hsmProviderResource{} }
func (r *hsmProviderResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_hsm_provider"
}
func (r *hsmProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess HSM provider plugin.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "class_name": schema.StringAttribute{Required: true}, "name": schema.StringAttribute{Required: true}, "configuration": schema.StringAttribute{Required: true, MarkdownDescription: "Plugin configuration encoded as a JSON object."}}}
}
func (r *hsmProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *hsmProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan hsmProviderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result hsmProviderAPIModel
	if err := r.client.Create(ctx, "hsmProviders", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "HSM provider", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *hsmProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state hsmProviderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result hsmProviderAPIModel
	if err := r.client.Read(ctx, "hsmProviders", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("HSM provider", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *hsmProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan hsmProviderModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result hsmProviderAPIModel
	if err := r.client.Update(ctx, "hsmProviders", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "HSM provider", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *hsmProviderResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state hsmProviderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "hsmProviders", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "HSM provider", err)...)
	}
}
func (r *hsmProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m hsmProviderModel) toAPI(diagnostics interface{ AddError(string, string) }) hsmProviderAPIModel {
	var configuration map[string]any
	if err := json.Unmarshal([]byte(m.Configuration.ValueString()), &configuration); err != nil {
		diagnostics.AddError("Invalid HSM provider configuration", "configuration must be a JSON object: "+err.Error())
	}
	return hsmProviderAPIModel{ClassName: m.ClassName.ValueString(), Name: m.Name.ValueString(), Configuration: configuration}
}
func (m *hsmProviderModel) fromAPI(api hsmProviderAPIModel, diagnostics interface{ AddError(string, string) }) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ClassName = types.StringValue(api.ClassName)
	m.Name = types.StringValue(api.Name)
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		encoded, err := json.Marshal(api.Configuration)
		if err != nil {
			diagnostics.AddError("Unable to encode HSM provider configuration", err.Error())
		} else {
			m.Configuration = types.StringValue(string(encoded))
		}
	}
}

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
	_ resource.Resource                = (*identityMappingResource)(nil)
	_ resource.ResourceWithConfigure   = (*identityMappingResource)(nil)
	_ resource.ResourceWithImportState = (*identityMappingResource)(nil)
)

type identityMappingResource struct{ client *client.Client }

type standaloneIdentityMappingModel struct {
	ID            types.String `tfsdk:"id"`
	ClassName     types.String `tfsdk:"class_name"`
	Name          types.String `tfsdk:"name"`
	Configuration types.String `tfsdk:"configuration"`
}

type identityMappingAPIModel struct {
	ID            json.RawMessage `json:"id,omitempty"`
	ClassName     string          `json:"className"`
	Name          string          `json:"name"`
	Configuration map[string]any  `json:"configuration"`
}

func NewIdentityMappingResource() resource.Resource { return &identityMappingResource{} }

func (r *identityMappingResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_identity_mapping"
}
func (r *identityMappingResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess identity mapping. Configuration is a JSON object encoded as a string for compatibility with the legacy provider.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"class_name":    schema.StringAttribute{Required: true},
		"name":          schema.StringAttribute{Required: true},
		"configuration": schema.StringAttribute{Required: true},
	}}
}
func (r *identityMappingResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *identityMappingResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan standaloneIdentityMappingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result identityMappingAPIModel
	if err := r.client.Create(ctx, "identityMappings", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "identity mapping", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *identityMappingResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state standaloneIdentityMappingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result identityMappingAPIModel
	if err := r.client.Read(ctx, "identityMappings", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("identity mapping", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *identityMappingResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan standaloneIdentityMappingModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result identityMappingAPIModel
	if err := r.client.Update(ctx, "identityMappings", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "identity mapping", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *identityMappingResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state standaloneIdentityMappingModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "identityMappings", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "identity mapping", err)...)
	}
}
func (r *identityMappingResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m standaloneIdentityMappingModel) toAPI(diagnostics interface{ AddError(string, string) }) identityMappingAPIModel {
	var configuration map[string]any
	if err := json.Unmarshal([]byte(m.Configuration.ValueString()), &configuration); err != nil {
		diagnostics.AddError("Invalid identity mapping configuration", "configuration must be a JSON object: "+err.Error())
	}
	return identityMappingAPIModel{ClassName: m.ClassName.ValueString(), Name: m.Name.ValueString(), Configuration: configuration}
}
func (m *standaloneIdentityMappingModel) fromAPI(api identityMappingAPIModel, diagnostics interface{ AddError(string, string) }) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ClassName = types.StringValue(api.ClassName)
	m.Name = types.StringValue(api.Name)
	// Concealed values are not queryable in PingAccess. Preserve the configured JSON on reads.
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		b, err := json.Marshal(api.Configuration)
		if err != nil {
			diagnostics.AddError("Unable to encode identity mapping configuration", err.Error())
		} else {
			m.Configuration = types.StringValue(string(b))
		}
	}
}

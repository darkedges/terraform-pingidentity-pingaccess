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
	_ resource.Resource                = (*siteAuthenticatorResource)(nil)
	_ resource.ResourceWithConfigure   = (*siteAuthenticatorResource)(nil)
	_ resource.ResourceWithImportState = (*siteAuthenticatorResource)(nil)
)

type siteAuthenticatorResource struct{ client *client.Client }

type siteAuthenticatorModel struct {
	ID            types.String `tfsdk:"id"`
	ClassName     types.String `tfsdk:"class_name"`
	Name          types.String `tfsdk:"name"`
	Configuration types.String `tfsdk:"configuration"`
}

type siteAuthenticatorAPIModel struct {
	ID            json.RawMessage `json:"id,omitempty"`
	ClassName     string          `json:"className"`
	Name          string          `json:"name"`
	Configuration map[string]any  `json:"configuration"`
}

func NewSiteAuthenticatorResource() resource.Resource { return &siteAuthenticatorResource{} }

func (r *siteAuthenticatorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_site_authenticator"
}

func (r *siteAuthenticatorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess site authenticator plugin.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"class_name":    schema.StringAttribute{Required: true},
		"name":          schema.StringAttribute{Required: true},
		"configuration": schema.StringAttribute{Required: true},
	}}
}

func (r *siteAuthenticatorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *siteAuthenticatorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan siteAuthenticatorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result siteAuthenticatorAPIModel
	if err := r.client.Create(ctx, "siteAuthenticators", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "site authenticator", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *siteAuthenticatorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state siteAuthenticatorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result siteAuthenticatorAPIModel
	if err := r.client.Read(ctx, "siteAuthenticators", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("site authenticator", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *siteAuthenticatorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan siteAuthenticatorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result siteAuthenticatorAPIModel
	if err := r.client.Update(ctx, "siteAuthenticators", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "site authenticator", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *siteAuthenticatorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state siteAuthenticatorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "siteAuthenticators", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "site authenticator", err)...)
	}
}

func (r *siteAuthenticatorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m siteAuthenticatorModel) toAPI(diagnostics interface{ AddError(string, string) }) siteAuthenticatorAPIModel {
	var configuration map[string]any
	if err := json.Unmarshal([]byte(m.Configuration.ValueString()), &configuration); err != nil {
		diagnostics.AddError("Invalid site authenticator configuration", "configuration must be a JSON object: "+err.Error())
	}
	return siteAuthenticatorAPIModel{ClassName: m.ClassName.ValueString(), Name: m.Name.ValueString(), Configuration: configuration}
}

func (m *siteAuthenticatorModel) fromAPI(api siteAuthenticatorAPIModel, diagnostics interface{ AddError(string, string) }) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ClassName = types.StringValue(api.ClassName)
	m.Name = types.StringValue(api.Name)
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		encoded, err := json.Marshal(api.Configuration)
		if err != nil {
			diagnostics.AddError("Unable to encode site authenticator configuration", err.Error())
		} else {
			m.Configuration = types.StringValue(string(encoded))
		}
	}
}

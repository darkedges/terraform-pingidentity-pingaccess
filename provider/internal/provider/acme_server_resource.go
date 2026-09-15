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
	_ resource.Resource                = (*acmeServerResource)(nil)
	_ resource.ResourceWithConfigure   = (*acmeServerResource)(nil)
	_ resource.ResourceWithImportState = (*acmeServerResource)(nil)
)

type acmeServerResource struct{ client *client.Client }
type acmeServerModel struct {
	ID           types.String `tfsdk:"id"`
	Name         types.String `tfsdk:"name"`
	URL          types.String `tfsdk:"url"`
	AcmeAccounts types.String `tfsdk:"acme_accounts"`
}
type acmeServerAPIModel struct {
	ID           json.RawMessage `json:"id,omitempty"`
	Name         string          `json:"name"`
	URL          string          `json:"url"`
	AcmeAccounts json.RawMessage `json:"acmeAccounts,omitempty"`
}

func NewAcmeServerResource() resource.Resource { return &acmeServerResource{} }
func (r *acmeServerResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_acme_server"
}
func (r *acmeServerResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess ACME server.", Attributes: map[string]schema.Attribute{
		"id":   schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name": schema.StringAttribute{Required: true}, "url": schema.StringAttribute{Required: true},
		"acme_accounts": schema.StringAttribute{Optional: true, Sensitive: true, MarkdownDescription: "ACME accounts encoded as a JSON array."},
	}}
}
func (r *acmeServerResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *acmeServerResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan acmeServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result acmeServerAPIModel
	if err := r.client.Create(ctx, "acme/servers", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "ACME server", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *acmeServerResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state acmeServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result acmeServerAPIModel
	if err := r.client.Read(ctx, "acme/servers", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("ACME server", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *acmeServerResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan acmeServerModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result acmeServerAPIModel
	if err := r.client.Update(ctx, "acme/servers", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "ACME server", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *acmeServerResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state acmeServerModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "acme/servers", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "ACME server", err)...)
	}
}
func (r *acmeServerResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m acmeServerModel) toAPI(diagnostics *diag.Diagnostics) acmeServerAPIModel {
	return acmeServerAPIModel{Name: m.Name.ValueString(), URL: m.URL.ValueString(), AcmeAccounts: acmeJSONValue(m.AcmeAccounts.ValueString(), diagnostics)}
}
func (m *acmeServerModel) fromAPI(api acmeServerAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.URL = types.StringValue(api.URL)
	if len(api.AcmeAccounts) > 0 && string(api.AcmeAccounts) != "null" {
		m.AcmeAccounts = types.StringValue(string(api.AcmeAccounts))
	}
}
func acmeJSONValue(value string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid ACME accounts", "acme_accounts must contain valid JSON: "+err.Error())
		return nil
	}
	if _, ok := decoded.([]any); !ok {
		diagnostics.AddError("Invalid ACME accounts", "acme_accounts must contain a JSON array")
		return nil
	}
	return json.RawMessage(value)
}

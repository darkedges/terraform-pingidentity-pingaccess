package provider

import (
	"context"
	"strconv"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*licenseResource)(nil)
	_ resource.ResourceWithConfigure   = (*licenseResource)(nil)
	_ resource.ResourceWithImportState = (*licenseResource)(nil)
)

type licenseResource struct{ client *client.Client }
type licenseModel struct {
	ID              types.String `tfsdk:"id"`
	ExpirationDate  types.String `tfsdk:"expiration_date"`
	Product         types.String `tfsdk:"product"`
	EnforcementType types.Int64  `tfsdk:"enforcement_type"`
	IssueDate       types.String `tfsdk:"issue_date"`
	MaxApplications types.Int64  `tfsdk:"max_applications"`
	Tier            types.String `tfsdk:"tier"`
	Name            types.String `tfsdk:"name"`
	Version         types.String `tfsdk:"version"`
	Organization    types.String `tfsdk:"organization"`
}
type licenseAPIModel struct {
	ExpirationDate  string `json:"expirationDate"`
	Product         string `json:"product"`
	EnforcementType int64  `json:"enforcementType"`
	IssueDate       string `json:"issueDate"`
	MaxApplications int64  `json:"maxApplications"`
	Tier            string `json:"tier"`
	Name            string `json:"name"`
	ID              int64  `json:"id"`
	Version         string `json:"version"`
	Organization    string `json:"organization"`
}

func NewLicenseResource() resource.Resource { return &licenseResource{} }
func (r *licenseResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_license"
}
func (r *licenseResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess license settings.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "expiration_date": schema.StringAttribute{Required: true}, "product": schema.StringAttribute{Required: true}, "enforcement_type": schema.Int64Attribute{Required: true}, "issue_date": schema.StringAttribute{Required: true}, "max_applications": schema.Int64Attribute{Required: true}, "tier": schema.StringAttribute{Required: true}, "name": schema.StringAttribute{Required: true}, "version": schema.StringAttribute{Required: true}, "organization": schema.StringAttribute{Required: true}}}
}
func (r *licenseResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *licenseResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan licenseModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result licenseAPIModel
	if err := r.client.Do(ctx, "PUT", "license", plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "license", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *licenseResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state licenseModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result licenseAPIModel
	if err := r.client.Do(ctx, "GET", "license", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("license", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *licenseResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan licenseModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result licenseAPIModel
	if err := r.client.Do(ctx, "PUT", "license", plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "license", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *licenseResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "license", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "license", err)...)
	}
}
func (r *licenseResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m licenseModel) toAPI() licenseAPIModel {
	return licenseAPIModel{ExpirationDate: m.ExpirationDate.ValueString(), Product: m.Product.ValueString(), EnforcementType: m.EnforcementType.ValueInt64(), IssueDate: m.IssueDate.ValueString(), MaxApplications: m.MaxApplications.ValueInt64(), Tier: m.Tier.ValueString(), Name: m.Name.ValueString(), Version: m.Version.ValueString(), Organization: m.Organization.ValueString()}
}
func (m *licenseModel) fromAPI(api licenseAPIModel) {
	m.ID = types.StringValue(strconv.FormatInt(api.ID, 10))
	m.ExpirationDate = types.StringValue(api.ExpirationDate)
	m.Product = types.StringValue(api.Product)
	m.EnforcementType = types.Int64Value(api.EnforcementType)
	m.IssueDate = types.StringValue(api.IssueDate)
	m.MaxApplications = types.Int64Value(api.MaxApplications)
	m.Tier = types.StringValue(api.Tier)
	m.Name = types.StringValue(api.Name)
	m.Version = types.StringValue(api.Version)
	m.Organization = types.StringValue(api.Organization)
}

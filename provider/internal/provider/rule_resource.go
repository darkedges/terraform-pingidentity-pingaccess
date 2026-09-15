package provider

import (
	"context"
	"encoding/json"
	"fmt"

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
	_ resource.Resource                = (*ruleResource)(nil)
	_ resource.ResourceWithConfigure   = (*ruleResource)(nil)
	_ resource.ResourceWithImportState = (*ruleResource)(nil)
)

type ruleResource struct{ client *client.Client }

type ruleModel struct {
	ID                    types.String `tfsdk:"id"`
	ClassName             types.String `tfsdk:"class_name"`
	Name                  types.String `tfsdk:"name"`
	SupportedDestinations types.Set    `tfsdk:"supported_destinations"`
	Configuration         types.String `tfsdk:"configuration"`
}

type ruleAPIModel struct {
	ID                    json.RawMessage `json:"id,omitempty"`
	ClassName             string          `json:"className"`
	Name                  string          `json:"name"`
	SupportedDestinations []string        `json:"supportedDestinations,omitempty"`
	Configuration         map[string]any  `json:"configuration"`
}

func NewRuleResource() resource.Resource { return &ruleResource{} }

func (r *ruleResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_rule"
}

func (r *ruleResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess policy rule. `configuration` remains a JSON string for compatibility with iwarapter/pingaccess v0.11.1.", Attributes: map[string]schema.Attribute{
		"id":                     schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"class_name":             schema.StringAttribute{Required: true},
		"name":                   schema.StringAttribute{Required: true},
		"supported_destinations": schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType},
		"configuration":          schema.StringAttribute{Required: true},
	}}
}

func (r *ruleResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *ruleResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan ruleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result ruleAPIModel
	if err := r.client.Create(ctx, "rules", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "rule", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ruleResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state ruleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result ruleAPIModel
	if err := r.client.Read(ctx, "rules", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("rule", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *ruleResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan ruleModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result ruleAPIModel
	if err := r.client.Update(ctx, "rules", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "rule", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *ruleResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state ruleModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "rules", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "rule", err)...)
	}
}

func (r *ruleResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m ruleModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) ruleAPIModel {
	var configuration map[string]any
	if err := json.Unmarshal([]byte(m.Configuration.ValueString()), &configuration); err != nil {
		diagnostics.AddError("Invalid rule configuration", fmt.Sprintf("configuration must be a JSON object: %s", err))
		return ruleAPIModel{}
	}
	var destinations []string
	if !m.SupportedDestinations.IsNull() && !m.SupportedDestinations.IsUnknown() {
		diagnostics.Append(m.SupportedDestinations.ElementsAs(ctx, &destinations, false)...)
	}
	return ruleAPIModel{ClassName: m.ClassName.ValueString(), Name: m.Name.ValueString(), SupportedDestinations: destinations, Configuration: configuration}
}

func (m *ruleModel) fromAPI(ctx context.Context, api ruleAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ClassName = types.StringValue(api.ClassName)
	m.Name = types.StringValue(api.Name)
	setStringSet(ctx, api.SupportedDestinations, &m.SupportedDestinations, diagnostics)
	// PingAccess fills in default rule settings on create/read. Preserve the
	// configured JSON to avoid Terraform's inconsistent-result error and only
	// hydrate configuration for imported resources with no configured value.
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		configuration, err := json.Marshal(api.Configuration)
		if err != nil {
			diagnostics.AddError("Unable to encode rule configuration", err.Error())
			return
		}
		m.Configuration = types.StringValue(string(configuration))
	}
}

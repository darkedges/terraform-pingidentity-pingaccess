package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*applicationNestedResource)(nil)
	_ resource.ResourceWithConfigure   = (*applicationNestedResource)(nil)
	_ resource.ResourceWithImportState = (*applicationNestedResource)(nil)
)

type applicationNestedResource struct{ client *client.Client }

type pathPatternModel struct {
	Pattern types.String `tfsdk:"pattern"`
	Type    types.String `tfsdk:"type"`
}

type pathPatternAPIModel struct {
	Pattern string `json:"pattern"`
	Type    string `json:"type"`
}

type responseGeneratorModel struct {
	ClassName     types.String `tfsdk:"class_name"`
	Configuration types.String `tfsdk:"configuration"`
}

type resourceTypeConfigurationModel struct {
	ResponseGenerator types.List `tfsdk:"response_generator"`
}

type responseGeneratorAPIModel struct {
	ClassName     string         `json:"className"`
	Configuration map[string]any `json:"configuration"`
}

type resourceTypeConfigurationAPIModel struct {
	ResponseGenerator *responseGeneratorAPIModel `json:"responseGenerator,omitempty"`
}

type applicationNestedModel struct {
	ID                              types.String `tfsdk:"id"`
	Anonymous                       types.Bool   `tfsdk:"anonymous"`
	ApplicationID                   types.String `tfsdk:"application_id"`
	AuditLevel                      types.String `tfsdk:"audit_level"`
	AuthenticationChallengePolicyID types.String `tfsdk:"authentication_challenge_policy_id"`
	DefaultAuthTypeOverride         types.String `tfsdk:"default_auth_type_override"`
	Enabled                         types.Bool   `tfsdk:"enabled"`
	Methods                         types.Set    `tfsdk:"methods"`
	Name                            types.String `tfsdk:"name"`
	PathPatterns                    types.Set    `tfsdk:"path_patterns"`
	PathPrefixes                    types.Set    `tfsdk:"path_prefixes"`
	Policy                          types.List   `tfsdk:"policy"`
	ResourceType                    types.String `tfsdk:"resource_type"`
	ResourceTypeConfiguration       types.List   `tfsdk:"resource_type_configuration"`
	RiskPolicyID                    types.Int64  `tfsdk:"risk_policy_id"`
	RootResource                    types.Bool   `tfsdk:"root_resource"`
	Unprotected                     types.Bool   `tfsdk:"unprotected"`
}

type applicationNestedAPIModel struct {
	ID                              json.RawMessage                    `json:"id,omitempty"`
	Anonymous                       bool                               `json:"anonymous"`
	ApplicationID                   int64                              `json:"applicationId"`
	AuditLevel                      string                             `json:"auditLevel"`
	AuthenticationChallengePolicyID string                             `json:"authenticationChallengePolicyId,omitempty"`
	DefaultAuthTypeOverride         string                             `json:"defaultAuthTypeOverride,omitempty"`
	Enabled                         bool                               `json:"enabled"`
	Methods                         []string                           `json:"methods"`
	Name                            string                             `json:"name"`
	PathPatterns                    []pathPatternAPIModel              `json:"pathPatterns,omitempty"`
	PathPrefixes                    []string                           `json:"pathPrefixes,omitempty"`
	Policy                          map[string][]policyItemAPIModel    `json:"policy,omitempty"`
	ResourceType                    string                             `json:"resourceType"`
	ResourceTypeConfiguration       *resourceTypeConfigurationAPIModel `json:"resourceTypeConfiguration,omitempty"`
	RiskPolicyID                    int64                              `json:"riskPolicyId"`
	RootResource                    bool                               `json:"rootResource"`
	Unprotected                     bool                               `json:"unprotected"`
}

func NewApplicationNestedResource() resource.Resource { return &applicationNestedResource{} }
func (r *applicationNestedResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_application_resource"
}

func (r *applicationNestedResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	responseGenerator := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"class_name": schema.StringAttribute{Required: true}, "configuration": schema.StringAttribute{Optional: true},
	}}}
	resp.Schema = schema.Schema{MarkdownDescription: "A resource nested beneath a PingAccess application.", Attributes: map[string]schema.Attribute{
		"id":                                 schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"anonymous":                          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"application_id":                     schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown(), stringplanmodifier.RequiresReplace()}},
		"audit_level":                        schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("ON")},
		"authentication_challenge_policy_id": schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("0")},
		"default_auth_type_override":         schema.StringAttribute{Optional: true},
		"enabled":                            schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(true)},
		"methods":                            schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType, MarkdownDescription: "Required for standard resources. For the automatically-created Root Resource, omit this field to preserve PingAccess's existing methods; those methods cannot be changed."},
		"name":                               schema.StringAttribute{Required: true},
		"path_prefixes":                      schema.SetAttribute{Optional: true, Computed: true, ElementType: types.StringType, DeprecationMessage: "Use path_patterns instead."},
		"resource_type":                      schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("Standard")},
		"risk_policy_id":                     schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(0)},
		"root_resource":                      schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"unprotected":                        schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
	}, Blocks: map[string]schema.Block{
		"path_patterns":               schema.SetNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{"pattern": schema.StringAttribute{Required: true}, "type": schema.StringAttribute{Required: true}}}},
		"policy":                      policyBlock(),
		"resource_type_configuration": schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Blocks: map[string]schema.Block{"response_generator": responseGenerator}}},
	}}
}

func (r *applicationNestedResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *applicationNestedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan applicationNestedModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.RootResource.ValueBool() {
		var list struct {
			Items []applicationNestedAPIModel `json:"items"`
		}
		relative := fmt.Sprintf("applications/%s/resources", url.PathEscape(plan.ApplicationID.ValueString()))
		if err := r.client.Do(ctx, "GET", relative, nil, &list); err != nil {
			resp.Diagnostics.Append(operationError("find", "root application resource", err)...)
			return
		}
		root, found := findRootApplicationResource(list.Items)
		if !found {
			resp.Diagnostics.AddError("Root application resource not found", "PingAccess did not return the automatically-created Root Resource.")
			return
		}
		if !rootResourceMethodsMatchPlan(ctx, plan.Methods, root.Methods, &resp.Diagnostics) {
			return
		}
		if !rootResourcePatternsMatchPlan(ctx, plan.PathPatterns, root.PathPatterns, &resp.Diagnostics) {
			return
		}
		if plan.Methods.IsNull() || plan.Methods.IsUnknown() {
			setStringSet(ctx, root.Methods, &plan.Methods, &resp.Diagnostics)
			if resp.Diagnostics.HasError() {
				return
			}
		}
		plan.ID = types.StringValue(apiID(root.ID))
		r.updateRootResource(ctx, &plan, root, &resp.Diagnostics)
		if !resp.Diagnostics.HasError() {
			resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
		}
		return
	}
	if !validateStandardResourceMethods(ctx, plan, &resp.Diagnostics) {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result applicationNestedAPIModel
	relative := fmt.Sprintf("applications/%s/resources", url.PathEscape(plan.ApplicationID.ValueString()))
	if err := r.client.Do(ctx, "POST", relative, body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "application resource", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *applicationNestedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state applicationNestedModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result applicationNestedAPIModel
	relative := fmt.Sprintf("applications/%s/resources/%s", url.PathEscape(state.ApplicationID.ValueString()), url.PathEscape(state.ID.ValueString()))
	if err := r.client.Do(ctx, "GET", relative, nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("application resource", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *applicationNestedResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan applicationNestedModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if plan.RootResource.ValueBool() {
		var root applicationNestedAPIModel
		relative := fmt.Sprintf("applications/%s/resources/%s", url.PathEscape(plan.ApplicationID.ValueString()), url.PathEscape(plan.ID.ValueString()))
		if err := r.client.Do(ctx, "GET", relative, nil, &root); err != nil {
			resp.Diagnostics.Append(operationError("read", "root application resource", err)...)
			return
		}
		if !rootResourceMethodsMatchPlan(ctx, plan.Methods, root.Methods, &resp.Diagnostics) {
			return
		}
		if !rootResourcePatternsMatchPlan(ctx, plan.PathPatterns, root.PathPatterns, &resp.Diagnostics) {
			return
		}
		r.updateRootResource(ctx, &plan, root, &resp.Diagnostics)
	} else {
		if !validateStandardResourceMethods(ctx, plan, &resp.Diagnostics) {
			return
		}
		r.update(ctx, &plan, &resp.Diagnostics)
	}
	if !resp.Diagnostics.HasError() {
		resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
	}
}

func (r *applicationNestedResource) updateRootResource(ctx context.Context, plan *applicationNestedModel, current applicationNestedAPIModel, diagnostics *diag.Diagnostics) {
	body := plan.toAPI(ctx, diagnostics)
	if diagnostics.HasError() {
		return
	}
	preserveRootResourceAPIFields(&body, current)
	var result applicationNestedAPIModel
	relative := fmt.Sprintf("applications/%s/resources/%s", url.PathEscape(plan.ApplicationID.ValueString()), url.PathEscape(plan.ID.ValueString()))
	if err := r.client.Do(ctx, "PUT", relative, body, &result); err != nil {
		diagnostics.Append(operationError("update", "application resource", err)...)
		return
	}
	plan.fromAPI(ctx, result, diagnostics)
}

func preserveRootResourceAPIFields(body *applicationNestedAPIModel, current applicationNestedAPIModel) {
	body.Methods = current.Methods
	body.PathPatterns = current.PathPatterns
	body.PathPrefixes = current.PathPrefixes
	if body.AuthenticationChallengePolicyID == "" {
		body.AuthenticationChallengePolicyID = current.AuthenticationChallengePolicyID
	}
}
func (r *applicationNestedResource) update(ctx context.Context, plan *applicationNestedModel, diagnostics *diag.Diagnostics) {
	body := plan.toAPI(ctx, diagnostics)
	if diagnostics.HasError() {
		return
	}
	var result applicationNestedAPIModel
	relative := fmt.Sprintf("applications/%s/resources/%s", url.PathEscape(plan.ApplicationID.ValueString()), url.PathEscape(plan.ID.ValueString()))
	if err := r.client.Do(ctx, "PUT", relative, body, &result); err != nil {
		diagnostics.Append(operationError("update", "application resource", err)...)
		return
	}
	plan.fromAPI(ctx, result, diagnostics)
}
func (r *applicationNestedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state applicationNestedModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() || state.RootResource.ValueBool() {
		return
	}
	relative := fmt.Sprintf("applications/%s/resources/%s", url.PathEscape(state.ApplicationID.ValueString()), url.PathEscape(state.ID.ValueString()))
	if err := r.client.Do(ctx, "DELETE", relative, nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "application resource", err)...)
	}
}
func (r *applicationNestedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.SplitN(req.ID, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected <application_id>/<resource_id>, got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("application_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
}

func findRootApplicationResource(items []applicationNestedAPIModel) (applicationNestedAPIModel, bool) {
	for _, item := range items {
		if item.Name == "Root Resource" {
			return item, true
		}
	}
	return applicationNestedAPIModel{}, false
}

func rootResourceMethodsMatchPlan(ctx context.Context, configured types.Set, existing []string, diagnostics *diag.Diagnostics) bool {
	if configured.IsNull() || configured.IsUnknown() {
		return true
	}
	var methods []string
	diagnostics.Append(configured.ElementsAs(ctx, &methods, false)...)
	if diagnostics.HasError() {
		return false
	}
	if equalStringSets(methods, existing) {
		return true
	}
	diagnostics.AddError("Cannot modify Root Resource methods", "PingAccess does not allow changing the methods of its automatically-created Root Resource. Omit `methods` when managing a Root Resource so the provider can preserve the server's current methods.")
	return false
}

func rootResourcePatternsMatchPlan(ctx context.Context, configured types.Set, existing []pathPatternAPIModel, diagnostics *diag.Diagnostics) bool {
	if configured.IsNull() || configured.IsUnknown() {
		return true
	}
	var patterns []pathPatternModel
	diagnostics.Append(configured.ElementsAs(ctx, &patterns, false)...)
	if diagnostics.HasError() {
		return false
	}
	configuredPatterns := make([]pathPatternAPIModel, 0, len(patterns))
	for _, pattern := range patterns {
		configuredPatterns = append(configuredPatterns, pathPatternAPIModel{Pattern: pattern.Pattern.ValueString(), Type: pattern.Type.ValueString()})
	}
	if equalPathPatternSets(configuredPatterns, existing) {
		return true
	}
	diagnostics.AddError("Cannot modify Root Resource path patterns", "The automatically-created Root Resource must keep its existing PingAccess path patterns. Omit `path_patterns` when managing a Root Resource.")
	return false
}

func equalPathPatternSets(left, right []pathPatternAPIModel) bool {
	if len(left) != len(right) {
		return false
	}
	values := make(map[string]int, len(left))
	for _, pattern := range left {
		values[pattern.Type+"\x00"+pattern.Pattern]++
	}
	for _, pattern := range right {
		key := pattern.Type + "\x00" + pattern.Pattern
		if values[key] == 0 {
			return false
		}
		values[key]--
	}
	return true
}

func validateStandardResourceMethods(ctx context.Context, plan applicationNestedModel, diagnostics *diag.Diagnostics) bool {
	if plan.RootResource.ValueBool() {
		return true
	}
	if plan.Methods.IsNull() || plan.Methods.IsUnknown() {
		diagnostics.AddError("Missing application resource methods", "`methods` must be set for a standard application resource.")
		return false
	}
	var methods []string
	diagnostics.Append(plan.Methods.ElementsAs(ctx, &methods, false)...)
	if diagnostics.HasError() {
		return false
	}
	if len(methods) == 0 {
		diagnostics.AddError("Missing application resource methods", "At least one HTTP method must be set for a standard application resource.")
		return false
	}
	return true
}

func equalStringSets(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	values := make(map[string]int, len(left))
	for _, value := range left {
		values[value]++
	}
	for _, value := range right {
		if values[value] == 0 {
			return false
		}
		values[value]--
	}
	return true
}

func (m applicationNestedModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) applicationNestedAPIModel {
	applicationID, err := strconv.ParseInt(m.ApplicationID.ValueString(), 10, 64)
	if err != nil {
		diagnostics.AddError("Invalid application_id", err.Error())
	}
	var methods, pathPrefixes []string
	diagnostics.Append(m.Methods.ElementsAs(ctx, &methods, false)...)
	if !m.PathPrefixes.IsNull() && !m.PathPrefixes.IsUnknown() {
		diagnostics.Append(m.PathPrefixes.ElementsAs(ctx, &pathPrefixes, false)...)
	}
	var patterns []pathPatternModel
	if !m.PathPatterns.IsNull() && !m.PathPatterns.IsUnknown() {
		diagnostics.Append(m.PathPatterns.ElementsAs(ctx, &patterns, false)...)
	}
	apiPatterns := make([]pathPatternAPIModel, 0, len(patterns))
	for _, p := range patterns {
		apiPatterns = append(apiPatterns, pathPatternAPIModel{Pattern: p.Pattern.ValueString(), Type: p.Type.ValueString()})
	}
	return applicationNestedAPIModel{Anonymous: m.Anonymous.ValueBool(), ApplicationID: applicationID, AuditLevel: m.AuditLevel.ValueString(), AuthenticationChallengePolicyID: optionalApplicationID(m.AuthenticationChallengePolicyID.ValueString()), DefaultAuthTypeOverride: m.DefaultAuthTypeOverride.ValueString(), Enabled: m.Enabled.ValueBool(), Methods: methods, Name: m.Name.ValueString(), PathPatterns: apiPatterns, PathPrefixes: pathPrefixes, Policy: policyToAPI(ctx, m.Policy, diagnostics), ResourceType: m.ResourceType.ValueString(), ResourceTypeConfiguration: resourceTypeConfigToAPI(ctx, m.ResourceTypeConfiguration, diagnostics), RiskPolicyID: m.RiskPolicyID.ValueInt64(), RootResource: m.RootResource.ValueBool(), Unprotected: m.Unprotected.ValueBool()}
}
func (m *applicationNestedModel) fromAPI(ctx context.Context, api applicationNestedAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Anonymous = types.BoolValue(api.Anonymous)
	m.ApplicationID = types.StringValue(strconv.FormatInt(api.ApplicationID, 10))
	m.AuditLevel = types.StringValue(api.AuditLevel)
	if api.AuthenticationChallengePolicyID != "" {
		m.AuthenticationChallengePolicyID = types.StringValue(api.AuthenticationChallengePolicyID)
	} else if m.AuthenticationChallengePolicyID.IsNull() || m.AuthenticationChallengePolicyID.IsUnknown() {
		m.AuthenticationChallengePolicyID = types.StringValue("0")
	}
	if api.DefaultAuthTypeOverride != "" || !m.DefaultAuthTypeOverride.IsNull() {
		m.DefaultAuthTypeOverride = types.StringValue(api.DefaultAuthTypeOverride)
	}
	m.Enabled = types.BoolValue(api.Enabled)
	setStringSet(ctx, api.Methods, &m.Methods, diagnostics)
	m.Name = types.StringValue(api.Name)
	if !m.PathPatterns.IsNull() && !m.PathPatterns.IsUnknown() {
		patterns := make([]pathPatternModel, 0, len(api.PathPatterns))
		for _, p := range api.PathPatterns {
			patterns = append(patterns, pathPatternModel{Pattern: types.StringValue(p.Pattern), Type: types.StringValue(p.Type)})
		}
		patternType := types.ObjectType{AttrTypes: map[string]attr.Type{"pattern": types.StringType, "type": types.StringType}}
		m.PathPatterns, _ = types.SetValueFrom(ctx, patternType, patterns)
	}
	setStringSet(ctx, api.PathPrefixes, &m.PathPrefixes, diagnostics)
	if api.Policy != nil || !m.Policy.IsNull() {
		m.Policy = policyFromAPIForState(ctx, m.Policy, api.Policy, diagnostics)
	}
	m.ResourceType = types.StringValue(api.ResourceType)
	m.RiskPolicyID = types.Int64Value(api.RiskPolicyID)
	m.RootResource = types.BoolValue(api.RootResource)
	m.Unprotected = types.BoolValue(api.Unprotected)
}

func resourceTypeConfigToAPI(ctx context.Context, value types.List, diagnostics *diag.Diagnostics) *resourceTypeConfigurationAPIModel {
	if value.IsNull() || value.IsUnknown() {
		return nil
	}
	var configs []resourceTypeConfigurationModel
	diagnostics.Append(value.ElementsAs(ctx, &configs, false)...)
	if len(configs) == 0 || configs[0].ResponseGenerator.IsNull() {
		return nil
	}
	var generators []responseGeneratorModel
	diagnostics.Append(configs[0].ResponseGenerator.ElementsAs(ctx, &generators, false)...)
	if len(generators) == 0 {
		return nil
	}
	configuration := map[string]any{}
	if !generators[0].Configuration.IsNull() && generators[0].Configuration.ValueString() != "" {
		if err := json.Unmarshal([]byte(generators[0].Configuration.ValueString()), &configuration); err != nil {
			diagnostics.AddError("Invalid response generator configuration", err.Error())
		}
	}
	return &resourceTypeConfigurationAPIModel{ResponseGenerator: &responseGeneratorAPIModel{ClassName: generators[0].ClassName.ValueString(), Configuration: configuration}}
}

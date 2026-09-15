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

type pingFederateRuntimeResource struct{ client *client.Client }
type pingFederateRuntimeModel struct {
	ID                        types.String `tfsdk:"id"`
	Issuer                    types.String `tfsdk:"issuer"`
	Targets                   types.List   `tfsdk:"targets"`
	SkipHostnameVerification  types.Bool   `tfsdk:"skip_hostname_verification"`
	ExpectedHostname          types.String `tfsdk:"expected_hostname"`
	BackChannelBasePath       types.String `tfsdk:"back_channel_base_path"`
	BackChannelSecure         types.Bool   `tfsdk:"back_channel_secure"`
	UseSLO                    types.Bool   `tfsdk:"use_slo"`
	PrivateKeyJWTAudienceType types.String `tfsdk:"private_key_jwt_audience_type"`
	Application               types.String `tfsdk:"application"`
	AvailabilityProfileID     types.Int64  `tfsdk:"availability_profile_id"`
	LoadBalancingStrategyID   types.Int64  `tfsdk:"load_balancing_strategy_id"`
	AuditLevel                types.String `tfsdk:"audit_level"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
	UseProxy                  types.Bool   `tfsdk:"use_proxy"`
	BasePath                  types.String `tfsdk:"base_path"`
	Host                      types.String `tfsdk:"host"`
	Port                      types.Int64  `tfsdk:"port"`
	Secure                    types.Bool   `tfsdk:"secure"`
}

var (
	_ resource.Resource                = (*pingFederateRuntimeResource)(nil)
	_ resource.ResourceWithConfigure   = (*pingFederateRuntimeResource)(nil)
	_ resource.ResourceWithImportState = (*pingFederateRuntimeResource)(nil)
)

func NewPingFederateRuntimeResource() resource.Resource { return &pingFederateRuntimeResource{} }

func (r *pingFederateRuntimeResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_pingfederate_runtime"
}

func (r *pingFederateRuntimeResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingFederate Runtime connection and back-channel settings.", Attributes: map[string]schema.Attribute{
		"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"issuer":  schema.StringAttribute{Required: true, MarkdownDescription: "Issuer URL PingAccess uses for the PingFederate runtime token provider."},
		"targets": schema.ListAttribute{Optional: true, Computed: true, ElementType: types.StringType}, "skip_hostname_verification": schema.BoolAttribute{Optional: true, Computed: true}, "expected_hostname": schema.StringAttribute{Optional: true, Computed: true},
		"back_channel_base_path": schema.StringAttribute{Optional: true, Computed: true}, "back_channel_secure": schema.BoolAttribute{Optional: true, Computed: true}, "use_slo": schema.BoolAttribute{Optional: true, Computed: true}, "private_key_jwt_audience_type": schema.StringAttribute{Optional: true, Computed: true},
		"application": schema.StringAttribute{Optional: true, Computed: true, MarkdownDescription: "PingFederate runtime application configuration encoded as JSON."}, "availability_profile_id": schema.Int64Attribute{Optional: true, Computed: true}, "load_balancing_strategy_id": schema.Int64Attribute{Optional: true, Computed: true},
		"audit_level": schema.StringAttribute{Optional: true, Computed: true}, "trusted_certificate_group_id": schema.Int64Attribute{Optional: true, Computed: true}, "use_proxy": schema.BoolAttribute{Optional: true, Computed: true}, "base_path": schema.StringAttribute{Optional: true, Computed: true},
		"host": schema.StringAttribute{Required: true}, "port": schema.Int64Attribute{Required: true}, "secure": schema.BoolAttribute{Optional: true, Computed: true},
	}}
}

func (r *pingFederateRuntimeResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *pingFederateRuntimeResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pingFederateRuntimeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pingFederateRuntimeResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pingFederateRuntimeModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result map[string]any
	if err := r.client.Do(ctx, "GET", "pingfederate/runtime", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("PingFederate runtime", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	r.fromAPI(ctx, &state, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pingFederateRuntimeResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan pingFederateRuntimeModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.write(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *pingFederateRuntimeResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "pingfederate/runtime", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "PingFederate runtime", err)...)
	}
}

func (r *pingFederateRuntimeResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *pingFederateRuntimeResource) write(ctx context.Context, model *pingFederateRuntimeModel, diagnostics *diag.Diagnostics) {
	targets := []string{}
	if !model.Targets.IsNull() && !model.Targets.IsUnknown() {
		diagnostics.Append(model.Targets.ElementsAs(ctx, &targets, false)...)
	}
	body := map[string]any{"issuer": model.Issuer.ValueString(), "targets": targets, "skipHostnameVerification": model.SkipHostnameVerification.ValueBool(), "expectedHostname": model.ExpectedHostname.ValueString(), "backChannelBasePath": model.BackChannelBasePath.ValueString(), "backChannelSecure": model.BackChannelSecure.ValueBool(), "useSlo": model.UseSLO.ValueBool(), "privateKeyJwtAudienceType": model.PrivateKeyJWTAudienceType.ValueString(), "availabilityProfileId": model.AvailabilityProfileID.ValueInt64(), "loadBalancingStrategyId": model.LoadBalancingStrategyID.ValueInt64(), "auditLevel": model.AuditLevel.ValueString(), "trustedCertificateGroupId": model.TrustedCertificateGroupID.ValueInt64(), "useProxy": model.UseProxy.ValueBool(), "basePath": model.BasePath.ValueString(), "host": model.Host.ValueString(), "port": model.Port.ValueInt64(), "secure": model.Secure.ValueBool()}
	if !model.Application.IsNull() && !model.Application.IsUnknown() && model.Application.ValueString() != "" {
		var app map[string]any
		if err := json.Unmarshal([]byte(model.Application.ValueString()), &app); err != nil {
			diagnostics.AddError("Invalid runtime application configuration", err.Error())
			return
		}
		body["application"] = app
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "pingfederate/runtime", body, &result); err != nil {
		diagnostics.Append(operationError("update", "PingFederate runtime", err)...)
		return
	}
	r.fromAPI(ctx, model, result, diagnostics)
	model.resolveUnknowns()
}

// Optional+computed fields that PingAccess omits from a successful PUT
// response must not remain unknown in the apply result. Represent absent API
// values as null; a subsequent Read will hydrate them if the API returns them.
func (m *pingFederateRuntimeModel) resolveUnknowns() {
	if m.Targets.IsUnknown() {
		m.Targets = types.ListNull(types.StringType)
	}
	if m.SkipHostnameVerification.IsUnknown() {
		m.SkipHostnameVerification = types.BoolNull()
	}
	if m.ExpectedHostname.IsUnknown() {
		m.ExpectedHostname = types.StringNull()
	}
	if m.BackChannelBasePath.IsUnknown() {
		m.BackChannelBasePath = types.StringNull()
	}
	if m.BackChannelSecure.IsUnknown() {
		m.BackChannelSecure = types.BoolNull()
	}
	if m.UseSLO.IsUnknown() {
		m.UseSLO = types.BoolNull()
	}
	if m.PrivateKeyJWTAudienceType.IsUnknown() {
		m.PrivateKeyJWTAudienceType = types.StringNull()
	}
	if m.Application.IsUnknown() {
		m.Application = types.StringNull()
	}
	if m.AvailabilityProfileID.IsUnknown() {
		m.AvailabilityProfileID = types.Int64Null()
	}
	if m.LoadBalancingStrategyID.IsUnknown() {
		m.LoadBalancingStrategyID = types.Int64Null()
	}
	if m.AuditLevel.IsUnknown() {
		m.AuditLevel = types.StringNull()
	}
	if m.TrustedCertificateGroupID.IsUnknown() {
		m.TrustedCertificateGroupID = types.Int64Null()
	}
	if m.UseProxy.IsUnknown() {
		m.UseProxy = types.BoolNull()
	}
	if m.BasePath.IsUnknown() {
		m.BasePath = types.StringNull()
	}
	if m.Secure.IsUnknown() {
		m.Secure = types.BoolNull()
	}
}

func (r *pingFederateRuntimeResource) fromAPI(ctx context.Context, model *pingFederateRuntimeModel, result map[string]any, diagnostics *diag.Diagnostics) {
	model.ID = types.StringValue("singleton")
	if v, ok := result["issuer"].(string); ok {
		model.Issuer = types.StringValue(v)
	}
	if v, ok := result["targets"].([]any); ok {
		values := make([]string, 0, len(v))
		for _, item := range v {
			if value, ok := item.(string); ok {
				values = append(values, value)
			}
		}
		list, err := types.ListValueFrom(ctx, types.StringType, values)
		if err == nil {
			model.Targets = list
		}
	}
	if v, ok := result["skipHostnameVerification"].(bool); ok {
		model.SkipHostnameVerification = types.BoolValue(v)
	}
	if v, ok := result["expectedHostname"].(string); ok {
		model.ExpectedHostname = types.StringValue(v)
	}
	if v, ok := result["backChannelBasePath"].(string); ok {
		model.BackChannelBasePath = types.StringValue(v)
	}
	if v, ok := result["backChannelSecure"].(bool); ok {
		model.BackChannelSecure = types.BoolValue(v)
	}
	if v, ok := result["useSlo"].(bool); ok {
		model.UseSLO = types.BoolValue(v)
	}
	if v, ok := result["privateKeyJwtAudienceType"].(string); ok {
		model.PrivateKeyJWTAudienceType = types.StringValue(v)
	}
	if v, ok := result["availabilityProfileId"].(float64); ok {
		model.AvailabilityProfileID = types.Int64Value(int64(v))
	}
	if v, ok := result["loadBalancingStrategyId"].(float64); ok {
		model.LoadBalancingStrategyID = types.Int64Value(int64(v))
	}
	if v, ok := result["auditLevel"].(string); ok {
		model.AuditLevel = types.StringValue(v)
	}
	if v, ok := result["trustedCertificateGroupId"].(float64); ok {
		model.TrustedCertificateGroupID = types.Int64Value(int64(v))
	}
	if v, ok := result["useProxy"].(bool); ok {
		model.UseProxy = types.BoolValue(v)
	}
	if v, ok := result["basePath"].(string); ok {
		model.BasePath = types.StringValue(v)
	}
	if v, ok := result["host"].(string); ok {
		model.Host = types.StringValue(v)
	}
	if v, ok := result["port"].(float64); ok {
		model.Port = types.Int64Value(int64(v))
	}
	if v, ok := result["secure"].(bool); ok {
		model.Secure = types.BoolValue(v)
	}
	if v, ok := result["application"]; ok {
		encoded, _ := json.Marshal(v)
		model.Application = types.StringValue(string(encoded))
	}
}

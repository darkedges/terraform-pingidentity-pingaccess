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

type pingFederateAdminResource struct{ client *client.Client }
type pingFederateAdminModel struct {
	ID                        types.String `tfsdk:"id"`
	AuthenticationType        types.String `tfsdk:"authentication_type"`
	AdminUsername             types.String `tfsdk:"admin_username"`
	AdminPassword             types.String `tfsdk:"admin_password"`
	SkipHostnameVerification  types.Bool   `tfsdk:"skip_hostname_verification"`
	ExpectedHostname          types.String `tfsdk:"expected_hostname"`
	AuditLevel                types.String `tfsdk:"audit_level"`
	TrustedCertificateGroupID types.Int64  `tfsdk:"trusted_certificate_group_id"`
	UseProxy                  types.Bool   `tfsdk:"use_proxy"`
	BasePath                  types.String `tfsdk:"base_path"`
	Host                      types.String `tfsdk:"host"`
	Port                      types.Int64  `tfsdk:"port"`
	Secure                    types.Bool   `tfsdk:"secure"`
	OAuthAuthenticationConfig types.String `tfsdk:"oauth_authentication_config"`
}

var (
	_ resource.Resource                = (*pingFederateAdminResource)(nil)
	_ resource.ResourceWithConfigure   = (*pingFederateAdminResource)(nil)
	_ resource.ResourceWithImportState = (*pingFederateAdminResource)(nil)
)

func NewPingFederateAdminResource() resource.Resource { return &pingFederateAdminResource{} }

func (r *pingFederateAdminResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_pingfederate_admin"
}

func (r *pingFederateAdminResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingFederate Administrative API connection settings.", Attributes: map[string]schema.Attribute{
		"id":                  schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"authentication_type": schema.StringAttribute{Optional: true, Computed: true}, "admin_username": schema.StringAttribute{Optional: true, Computed: true}, "admin_password": schema.StringAttribute{Optional: true, Sensitive: true},
		"skip_hostname_verification": schema.BoolAttribute{Optional: true, Computed: true}, "expected_hostname": schema.StringAttribute{Optional: true, Computed: true}, "audit_level": schema.StringAttribute{Optional: true, Computed: true},
		"trusted_certificate_group_id": schema.Int64Attribute{Optional: true, Computed: true}, "use_proxy": schema.BoolAttribute{Optional: true, Computed: true}, "base_path": schema.StringAttribute{Optional: true, Computed: true},
		"host": schema.StringAttribute{Required: true}, "port": schema.Int64Attribute{Required: true}, "secure": schema.BoolAttribute{Optional: true, Computed: true},
		"oauth_authentication_config": schema.StringAttribute{Optional: true, Computed: true, Sensitive: true, MarkdownDescription: "OAuth authentication configuration encoded as JSON."},
	}}
}

func (r *pingFederateAdminResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *pingFederateAdminResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan pingFederateAdminModel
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

func (r *pingFederateAdminResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state pingFederateAdminModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result map[string]any
	if err := r.client.Do(ctx, "GET", "pingfederate/admin", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("PingFederate admin", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *pingFederateAdminResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan pingFederateAdminModel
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

func (r *pingFederateAdminResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "pingfederate/admin", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "PingFederate admin", err)...)
	}
}

func (r *pingFederateAdminResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *pingFederateAdminResource) write(ctx context.Context, model *pingFederateAdminModel, diagnostics *diag.Diagnostics) {
	body := map[string]any{"authenticationType": model.AuthenticationType.ValueString(), "adminUsername": model.AdminUsername.ValueString(), "skipHostnameVerification": model.SkipHostnameVerification.ValueBool(), "expectedHostname": model.ExpectedHostname.ValueString(), "auditLevel": model.AuditLevel.ValueString(), "trustedCertificateGroupId": model.TrustedCertificateGroupID.ValueInt64(), "useProxy": model.UseProxy.ValueBool(), "basePath": model.BasePath.ValueString(), "host": model.Host.ValueString(), "port": model.Port.ValueInt64(), "secure": model.Secure.ValueBool()}
	if !model.AdminPassword.IsNull() && !model.AdminPassword.IsUnknown() && model.AdminPassword.ValueString() != "" {
		body["adminPassword"] = map[string]any{"value": model.AdminPassword.ValueString()}
	}
	if !model.OAuthAuthenticationConfig.IsNull() && !model.OAuthAuthenticationConfig.IsUnknown() && model.OAuthAuthenticationConfig.ValueString() != "" {
		var config map[string]any
		if err := json.Unmarshal([]byte(model.OAuthAuthenticationConfig.ValueString()), &config); err != nil {
			diagnostics.AddError("Invalid OAuth authentication configuration", err.Error())
			return
		}
		body["oAuthAuthenticationConfig"] = config
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "pingfederate/admin", body, &result); err != nil {
		diagnostics.Append(operationError("update", "PingFederate admin", err)...)
		return
	}
	model.ID = types.StringValue("singleton")
	model.fromAPI(result)
}

func (m *pingFederateAdminModel) fromAPI(result map[string]any) {
	m.ID = types.StringValue("singleton")
	if v, ok := result["authenticationType"].(string); ok {
		m.AuthenticationType = types.StringValue(v)
	}
	if v, ok := result["adminUsername"].(string); ok {
		m.AdminUsername = types.StringValue(v)
	}
	if v, ok := result["skipHostnameVerification"].(bool); ok {
		m.SkipHostnameVerification = types.BoolValue(v)
	}
	if v, ok := result["expectedHostname"].(string); ok {
		m.ExpectedHostname = types.StringValue(v)
	}
	if v, ok := result["auditLevel"].(string); ok {
		m.AuditLevel = types.StringValue(v)
	}
	if v, ok := result["trustedCertificateGroupId"].(float64); ok {
		m.TrustedCertificateGroupID = types.Int64Value(int64(v))
	}
	if v, ok := result["useProxy"].(bool); ok {
		m.UseProxy = types.BoolValue(v)
	}
	if v, ok := result["basePath"].(string); ok {
		m.BasePath = types.StringValue(v)
	}
	if v, ok := result["host"].(string); ok {
		m.Host = types.StringValue(v)
	}
	if v, ok := result["port"].(float64); ok {
		m.Port = types.Int64Value(int64(v))
	}
	if v, ok := result["secure"].(bool); ok {
		m.Secure = types.BoolValue(v)
	}
	if m.OAuthAuthenticationConfig.IsNull() || m.OAuthAuthenticationConfig.IsUnknown() {
		if v, ok := result["oAuthAuthenticationConfig"]; ok {
			encoded, _ := json.Marshal(v)
			m.OAuthAuthenticationConfig = types.StringValue(string(encoded))
		}
	}
}

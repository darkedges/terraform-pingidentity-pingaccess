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

type oidcProviderResource struct{ client *client.Client }
type oidcProviderModel struct {
	ID                         types.String `tfsdk:"id"`
	Description                types.String `tfsdk:"description"`
	Issuer                     types.String `tfsdk:"issuer"`
	TrustedCertificateGroupID  types.Int64  `tfsdk:"trusted_certificate_group_id"`
	UseProxy                   types.Bool   `tfsdk:"use_proxy"`
	PrivateKeyJWTAudienceType  types.String `tfsdk:"private_key_jwt_audience_type"`
	AuditLevel                 types.String `tfsdk:"audit_level"`
	QueryParameters            types.String `tfsdk:"query_parameters"`
	UseSLO                     types.Bool   `tfsdk:"use_slo"`
	TrackIDToken               types.Bool   `tfsdk:"track_id_token"`
	RequestSupportedScopesOnly types.Bool   `tfsdk:"request_supported_scopes_only"`
	Plugin                     types.String `tfsdk:"plugin"`
}

var (
	_ resource.Resource                = (*oidcProviderResource)(nil)
	_ resource.ResourceWithConfigure   = (*oidcProviderResource)(nil)
	_ resource.ResourceWithImportState = (*oidcProviderResource)(nil)
)

func NewOIDCProviderResource() resource.Resource { return &oidcProviderResource{} }

func (r *oidcProviderResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_oidc_provider"
}

func (r *oidcProviderResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess third-party OpenID Connect provider settings.", Attributes: map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"description": schema.StringAttribute{Optional: true}, "issuer": schema.StringAttribute{Required: true}, "trusted_certificate_group_id": schema.Int64Attribute{Optional: true}, "use_proxy": schema.BoolAttribute{Optional: true},
		"private_key_jwt_audience_type": schema.StringAttribute{Optional: true}, "audit_level": schema.StringAttribute{Optional: true}, "query_parameters": schema.StringAttribute{Optional: true, MarkdownDescription: "OIDC query parameters encoded as JSON."},
		"use_slo": schema.BoolAttribute{Optional: true}, "track_id_token": schema.BoolAttribute{Optional: true}, "request_supported_scopes_only": schema.BoolAttribute{Optional: true}, "plugin": schema.StringAttribute{Optional: true, MarkdownDescription: "OIDC provider plugin configuration encoded as JSON."},
	}}
}

func (r *oidcProviderResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *oidcProviderResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan oidcProviderModel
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

func (r *oidcProviderResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state oidcProviderModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result map[string]any
	if err := r.client.Do(ctx, "GET", "oidc/provider", nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound("OIDC provider", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	r.fromAPI(&state, result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *oidcProviderResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan oidcProviderModel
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

func (r *oidcProviderResource) Delete(ctx context.Context, _ resource.DeleteRequest, resp *resource.DeleteResponse) {
	if err := r.client.Do(ctx, "DELETE", "oidc/provider", nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "OIDC provider", err)...)
	}
}

func (r *oidcProviderResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *oidcProviderResource) write(ctx context.Context, model *oidcProviderModel, diagnostics *diag.Diagnostics) {
	body := map[string]any{"description": model.Description.ValueString(), "issuer": model.Issuer.ValueString(), "trustedCertificateGroupId": model.TrustedCertificateGroupID.ValueInt64(), "useProxy": model.UseProxy.ValueBool(), "privateKeyJwtAudienceType": model.PrivateKeyJWTAudienceType.ValueString(), "auditLevel": model.AuditLevel.ValueString(), "useSlo": model.UseSLO.ValueBool(), "trackIdToken": model.TrackIDToken.ValueBool(), "requestSupportedScopesOnly": model.RequestSupportedScopesOnly.ValueBool()}
	for _, field := range []struct {
		name  string
		value types.String
	}{{"queryParameters", model.QueryParameters}, {"plugin", model.Plugin}} {
		if !field.value.IsNull() && !field.value.IsUnknown() && field.value.ValueString() != "" {
			var decoded any
			if err := json.Unmarshal([]byte(field.value.ValueString()), &decoded); err != nil {
				diagnostics.AddError("Invalid OIDC provider "+field.name, err.Error())
				return
			}
			body[field.name] = decoded
		}
	}
	var result map[string]any
	if err := r.client.Do(ctx, "PUT", "oidc/provider", body, &result); err != nil {
		diagnostics.Append(operationError("update", "OIDC provider", err)...)
		return
	}
	r.fromAPI(model, result)
}

func (r *oidcProviderResource) fromAPI(model *oidcProviderModel, result map[string]any) {
	model.ID = types.StringValue("singleton")
	if v, ok := result["description"].(string); ok {
		model.Description = types.StringValue(v)
	}
	if v, ok := result["issuer"].(string); ok {
		model.Issuer = types.StringValue(v)
	}
	if v, ok := result["trustedCertificateGroupId"].(float64); ok {
		model.TrustedCertificateGroupID = types.Int64Value(int64(v))
	}
	if v, ok := result["useProxy"].(bool); ok {
		model.UseProxy = types.BoolValue(v)
	}
	if v, ok := result["privateKeyJwtAudienceType"].(string); ok {
		model.PrivateKeyJWTAudienceType = types.StringValue(v)
	}
	if v, ok := result["auditLevel"].(string); ok {
		model.AuditLevel = types.StringValue(v)
	}
	if v, ok := result["useSlo"].(bool); ok {
		model.UseSLO = types.BoolValue(v)
	}
	if v, ok := result["trackIdToken"].(bool); ok {
		model.TrackIDToken = types.BoolValue(v)
	}
	if v, ok := result["requestSupportedScopesOnly"].(bool); ok {
		model.RequestSupportedScopesOnly = types.BoolValue(v)
	}
	if v, ok := result["queryParameters"]; ok {
		encoded, _ := json.Marshal(v)
		model.QueryParameters = types.StringValue(string(encoded))
	}
	if v, ok := result["plugin"]; ok {
		encoded, _ := json.Marshal(v)
		model.Plugin = types.StringValue(string(encoded))
	}
}

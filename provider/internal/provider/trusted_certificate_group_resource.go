package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/booldefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*trustedCertificateGroupResource)(nil)
	_ resource.ResourceWithConfigure   = (*trustedCertificateGroupResource)(nil)
	_ resource.ResourceWithImportState = (*trustedCertificateGroupResource)(nil)
)

type trustedCertificateGroupResource struct{ client *client.Client }

type revocationCheckingModel struct {
	CRLChecking            types.Bool `tfsdk:"crl_checking"`
	OCSP                   types.Bool `tfsdk:"ocsp"`
	DenyRevocationUnknown  types.Bool `tfsdk:"deny_revocation_status_unknown"`
	SupportDisorderedChain types.Bool `tfsdk:"support_disordered_chain"`
	SkipTrustAnchors       types.Bool `tfsdk:"skip_trust_anchors"`
}

type trustedCertificateGroupModel struct {
	ID                         types.String `tfsdk:"id"`
	Name                       types.String `tfsdk:"name"`
	CertIDs                    types.Set    `tfsdk:"cert_ids"`
	IgnoreAllCertificateErrors types.Bool   `tfsdk:"ignore_all_certificate_errors"`
	SkipCertificateDateCheck   types.Bool   `tfsdk:"skip_certificate_date_check"`
	SystemGroup                types.Bool   `tfsdk:"system_group"`
	UseJavaTrustStore          types.Bool   `tfsdk:"use_java_trust_store"`
	RevocationChecking         types.List   `tfsdk:"revocation_checking"`
}

type revocationCheckingAPIModel struct {
	CRLChecking            bool `json:"crlChecking"`
	OCSP                   bool `json:"ocsp"`
	DenyRevocationUnknown  bool `json:"denyRevocationStatusUnknown"`
	SupportDisorderedChain bool `json:"supportDisorderedChain"`
	SkipTrustAnchors       bool `json:"skipTrustAnchors"`
}

type trustedCertificateGroupAPIModel struct {
	ID                         json.RawMessage             `json:"id,omitempty"`
	Name                       string                      `json:"name"`
	CertIDs                    []int64                     `json:"certIds,omitempty"`
	IgnoreAllCertificateErrors bool                        `json:"ignoreAllCertificateErrors"`
	SkipCertificateDateCheck   bool                        `json:"skipCertificateDateCheck"`
	SystemGroup                bool                        `json:"systemGroup"`
	UseJavaTrustStore          bool                        `json:"useJavaTrustStore"`
	RevocationChecking         *revocationCheckingAPIModel `json:"revocationChecking,omitempty"`
}

func NewTrustedCertificateGroupResource() resource.Resource {
	return &trustedCertificateGroupResource{}
}
func (r *trustedCertificateGroupResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_trusted_certificate_group"
}
func (r *trustedCertificateGroupResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	revocation := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"crl_checking":                   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"ocsp":                           schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"deny_revocation_status_unknown": schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"support_disordered_chain":       schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"skip_trust_anchors":             schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
	}}}
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess trusted certificate group.", Attributes: map[string]schema.Attribute{
		"id":                            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                          schema.StringAttribute{Required: true},
		"cert_ids":                      schema.SetAttribute{Optional: true, ElementType: types.StringType},
		"ignore_all_certificate_errors": schema.BoolAttribute{Optional: true, Computed: true, DeprecationMessage: "Read-only for the Trust Any system group."},
		"skip_certificate_date_check":   schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
		"system_group":                  schema.BoolAttribute{Computed: true},
		"use_java_trust_store":          schema.BoolAttribute{Optional: true, Computed: true, Default: booldefault.StaticBool(false)},
	}, Blocks: map[string]schema.Block{"revocation_checking": revocation}}
}
func (r *trustedCertificateGroupResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *trustedCertificateGroupResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan trustedCertificateGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result trustedCertificateGroupAPIModel
	if err := r.client.Create(ctx, "trustedCertificateGroups", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "trusted certificate group", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *trustedCertificateGroupResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state trustedCertificateGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result trustedCertificateGroupAPIModel
	if err := r.client.Read(ctx, "trustedCertificateGroups", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("trusted certificate group", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *trustedCertificateGroupResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan trustedCertificateGroupModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result trustedCertificateGroupAPIModel
	if err := r.client.Update(ctx, "trustedCertificateGroups", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "trusted certificate group", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *trustedCertificateGroupResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state trustedCertificateGroupModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "trustedCertificateGroups", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "trusted certificate group", err)...)
	}
}
func (r *trustedCertificateGroupResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m trustedCertificateGroupModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) trustedCertificateGroupAPIModel {
	result := trustedCertificateGroupAPIModel{Name: m.Name.ValueString(), IgnoreAllCertificateErrors: m.IgnoreAllCertificateErrors.ValueBool(), SkipCertificateDateCheck: m.SkipCertificateDateCheck.ValueBool(), SystemGroup: m.SystemGroup.ValueBool(), UseJavaTrustStore: m.UseJavaTrustStore.ValueBool()}
	result.CertIDs = stringIDsToInt64(ctx, m.CertIDs, diagnostics)
	if !m.RevocationChecking.IsNull() && !m.RevocationChecking.IsUnknown() {
		var values []revocationCheckingModel
		diagnostics.Append(m.RevocationChecking.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			v := values[0]
			result.RevocationChecking = &revocationCheckingAPIModel{CRLChecking: v.CRLChecking.ValueBool(), OCSP: v.OCSP.ValueBool(), DenyRevocationUnknown: v.DenyRevocationUnknown.ValueBool(), SupportDisorderedChain: v.SupportDisorderedChain.ValueBool(), SkipTrustAnchors: v.SkipTrustAnchors.ValueBool()}
		}
	}
	return result
}
func (m *trustedCertificateGroupModel) fromAPI(ctx context.Context, api trustedCertificateGroupAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.IgnoreAllCertificateErrors = types.BoolValue(api.IgnoreAllCertificateErrors)
	m.SkipCertificateDateCheck = types.BoolValue(api.SkipCertificateDateCheck)
	m.SystemGroup = types.BoolValue(api.SystemGroup)
	m.UseJavaTrustStore = types.BoolValue(api.UseJavaTrustStore)
	int64IDsToStringSet(ctx, api.CertIDs, &m.CertIDs, diagnostics)
	// revocation_checking is an optional configuration block, not a computed
	// attribute. PingAccess may return its default block even when the user
	// omitted it, so only hydrate it when it was configured or already present
	// in state. Otherwise apply would change the block count from 0 to 1.
	if api.RevocationChecking != nil && !m.RevocationChecking.IsNull() {
		v := api.RevocationChecking
		rm := revocationCheckingModel{CRLChecking: types.BoolValue(v.CRLChecking), OCSP: types.BoolValue(v.OCSP), DenyRevocationUnknown: types.BoolValue(v.DenyRevocationUnknown), SupportDisorderedChain: types.BoolValue(v.SupportDisorderedChain), SkipTrustAnchors: types.BoolValue(v.SkipTrustAnchors)}
		m.RevocationChecking, _ = types.ListValueFrom(ctx, revocationObjectType(), []revocationCheckingModel{rm})
	}
}
func revocationObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{"crl_checking": types.BoolType, "ocsp": types.BoolType, "deny_revocation_status_unknown": types.BoolType, "support_disordered_chain": types.BoolType, "skip_trust_anchors": types.BoolType}}
}

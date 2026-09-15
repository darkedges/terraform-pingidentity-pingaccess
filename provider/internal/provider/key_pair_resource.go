package provider

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"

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
	_ resource.Resource                = (*keyPairResource)(nil)
	_ resource.ResourceWithConfigure   = (*keyPairResource)(nil)
	_ resource.ResourceWithImportState = (*keyPairResource)(nil)
)

type keyPairResource struct{ client *client.Client }
type keyPairModel struct {
	ID                      types.String `tfsdk:"id"`
	Alias                   types.String `tfsdk:"alias"`
	CommonName              types.String `tfsdk:"common_name"`
	Organization            types.String `tfsdk:"organization"`
	OrganizationUnit        types.String `tfsdk:"organization_unit"`
	City                    types.String `tfsdk:"city"`
	State                   types.String `tfsdk:"state"`
	Country                 types.String `tfsdk:"country"`
	ValidDays               types.Int64  `tfsdk:"valid_days"`
	KeyAlgorithm            types.String `tfsdk:"key_algorithm"`
	SignatureAlgorithm      types.String `tfsdk:"signature_algorithm"`
	KeySize                 types.Int64  `tfsdk:"key_size"`
	HSMProviderID           types.Int64  `tfsdk:"hsm_provider_id"`
	SubjectAlternativeNames types.String `tfsdk:"subject_alternative_names"`
	FileData                types.String `tfsdk:"file_data"`
	ChainCertificates       types.List   `tfsdk:"chain_certificates"`
	Password                types.String `tfsdk:"password"`
	SubjectDN               types.String `tfsdk:"subject_dn"`
	IssuerDN                types.String `tfsdk:"issuer_dn"`
	Status                  types.String `tfsdk:"status"`
	CSRPending              types.Bool   `tfsdk:"csr_pending"`
}
type keyPairAPIModel struct {
	ID                      json.RawMessage      `json:"id,omitempty"`
	Alias                   string               `json:"alias"`
	CommonName              string               `json:"commonName,omitempty"`
	Organization            string               `json:"organization,omitempty"`
	OrganizationUnit        string               `json:"organizationUnit,omitempty"`
	City                    string               `json:"city,omitempty"`
	State                   string               `json:"state,omitempty"`
	Country                 string               `json:"country,omitempty"`
	ValidDays               int64                `json:"validDays,omitempty"`
	KeyAlgorithm            string               `json:"keyAlgorithm,omitempty"`
	SignatureAlgorithm      string               `json:"signatureAlgorithm,omitempty"`
	KeySize                 int64                `json:"keySize,omitempty"`
	HSMProviderID           int64                `json:"hsmProviderId,omitempty"`
	SubjectAlternativeNames json.RawMessage      `json:"subjectAlternativeNames,omitempty"`
	FileData                string               `json:"fileData,omitempty"`
	ChainCertificates       stringOrObjectList   `json:"chainCertificates,omitempty"`
	Password                *hiddenFieldAPIModel `json:"password,omitempty"`
	SubjectDN               string               `json:"subjectDn,omitempty"`
	IssuerDN                string               `json:"issuerDn,omitempty"`
	Status                  string               `json:"status,omitempty"`
	CSRPending              bool                 `json:"csrPending,omitempty"`
}

// PingAccess versions differ in the shape of chainCertificates: imports may
// return certificate descriptor objects while older endpoints return strings.
// The Terraform attribute remains a list of strings, so accept either shape
// and retain string values when present.
type stringOrObjectList []string

func (v *stringOrObjectList) UnmarshalJSON(data []byte) error {
	var items []json.RawMessage
	if err := json.Unmarshal(data, &items); err != nil {
		return err
	}
	result := make([]string, 0, len(items))
	for _, item := range items {
		var value string
		if json.Unmarshal(item, &value) == nil {
			result = append(result, value)
			continue
		}
		// Object entries are metadata returned by PingAccess. Their complete
		// representation is not accepted by the legacy string attribute.
	}
	*v = result
	return nil
}

func NewKeyPairResource() resource.Resource { return &keyPairResource{} }
func (r *keyPairResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_key_pair"
}
func (r *keyPairResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess key pair. Provide generation fields or file_data for PKCS#12/PEM import.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "alias": schema.StringAttribute{Required: true}, "common_name": schema.StringAttribute{Optional: true}, "organization": schema.StringAttribute{Optional: true}, "organization_unit": schema.StringAttribute{Optional: true}, "city": schema.StringAttribute{Optional: true}, "state": schema.StringAttribute{Optional: true}, "country": schema.StringAttribute{Optional: true}, "valid_days": schema.Int64Attribute{Optional: true}, "key_algorithm": schema.StringAttribute{Optional: true}, "signature_algorithm": schema.StringAttribute{Optional: true}, "key_size": schema.Int64Attribute{Optional: true}, "hsm_provider_id": schema.Int64Attribute{Optional: true}, "subject_alternative_names": schema.StringAttribute{Optional: true, MarkdownDescription: "Subject alternative names encoded as JSON."}, "file_data": schema.StringAttribute{Optional: true, Sensitive: true}, "chain_certificates": schema.ListAttribute{Optional: true, ElementType: types.StringType}, "password": schema.StringAttribute{Optional: true, Sensitive: true}, "subject_dn": schema.StringAttribute{Computed: true}, "issuer_dn": schema.StringAttribute{Computed: true}, "status": schema.StringAttribute{Computed: true}, "csr_pending": schema.BoolAttribute{Computed: true}}}
}
func (r *keyPairResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *keyPairResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyPairModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := "keyPairs/generate"
	if !plan.FileData.IsNull() && !plan.FileData.IsUnknown() && plan.FileData.ValueString() != "" {
		endpoint = "keyPairs/import"
	}
	var result keyPairAPIModel
	if err := r.client.Do(ctx, "POST", endpoint, body, &result); err != nil {
		// A previous interrupted apply can leave the imported key pair in
		// PingAccess while Terraform has no state for it. Adopt an existing
		// object with the same alias when the API reports that conflict.
		if isKeyPairAliasConflict(err) {
			var list struct {
				Items []keyPairAPIModel `json:"items"`
			}
			if listErr := r.client.Do(ctx, http.MethodGet, "keyPairs", nil, &list); listErr == nil {
				for _, item := range list.Items {
					if item.Alias == plan.Alias.ValueString() {
						plan.fromAPI(item)
						resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
						return
					}
				}
			}
		}
		resp.Diagnostics.Append(operationError("create", "key pair", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func isKeyPairAliasConflict(err error) bool {
	apiErr, ok := err.(*client.APIError)
	return ok && apiErr.StatusCode == http.StatusUnprocessableEntity && strings.Contains(strings.ToLower(apiErr.Body), "key pair already exists")
}
func (r *keyPairResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyPairModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result keyPairAPIModel
	if err := r.client.Read(ctx, "keyPairs", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("key pair", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	result.FileData = ""
	result.Password = nil
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *keyPairResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan keyPairModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(ctx, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result keyPairAPIModel
	if err := r.client.Update(ctx, "keyPairs", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "key pair", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *keyPairResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state keyPairModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "keyPairs", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "key pair", err)...)
	}
}
func (r *keyPairResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m keyPairModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) keyPairAPIModel {
	var chains []string
	if !m.ChainCertificates.IsNull() && !m.ChainCertificates.IsUnknown() {
		diagnostics.Append(m.ChainCertificates.ElementsAs(ctx, &chains, false)...)
	}
	var password *hiddenFieldAPIModel
	if !m.Password.IsNull() && !m.Password.IsUnknown() && m.Password.ValueString() != "" {
		password = &hiddenFieldAPIModel{Value: m.Password.ValueString()}
	}
	return keyPairAPIModel{Alias: m.Alias.ValueString(), CommonName: m.CommonName.ValueString(), Organization: m.Organization.ValueString(), OrganizationUnit: m.OrganizationUnit.ValueString(), City: m.City.ValueString(), State: m.State.ValueString(), Country: m.Country.ValueString(), ValidDays: m.ValidDays.ValueInt64(), KeyAlgorithm: m.KeyAlgorithm.ValueString(), SignatureAlgorithm: m.SignatureAlgorithm.ValueString(), KeySize: m.KeySize.ValueInt64(), HSMProviderID: m.HSMProviderID.ValueInt64(), SubjectAlternativeNames: keyPairJSONValue(m.SubjectAlternativeNames.ValueString(), diagnostics), FileData: m.FileData.ValueString(), ChainCertificates: stringOrObjectList(chains), Password: password}
}
func (m *keyPairModel) fromAPI(api keyPairAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Alias = types.StringValue(api.Alias)
	if api.CommonName != "" || (!m.CommonName.IsNull() && !m.CommonName.IsUnknown()) {
		m.CommonName = types.StringValue(api.CommonName)
	}
	m.SubjectDN = types.StringValue(api.SubjectDN)
	m.IssuerDN = types.StringValue(api.IssuerDN)
	m.Status = types.StringValue(api.Status)
	m.CSRPending = types.BoolValue(api.CSRPending)
	if api.FileData != "" {
		m.FileData = types.StringValue(api.FileData)
	}
}
func keyPairJSONValue(value string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid subject alternative names", "subject_alternative_names must contain valid JSON: "+err.Error())
		return nil
	}
	if _, ok := decoded.([]any); !ok {
		diagnostics.AddError("Invalid subject alternative names", "subject_alternative_names must contain a JSON array")
		return nil
	}
	return json.RawMessage(value)
}

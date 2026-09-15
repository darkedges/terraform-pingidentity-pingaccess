package provider

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*certificateResource)(nil)
	_ resource.ResourceWithConfigure   = (*certificateResource)(nil)
	_ resource.ResourceWithImportState = (*certificateResource)(nil)
)

type certificateResource struct{ client *client.Client }
type certificateModel struct {
	ID                 types.String `tfsdk:"id"`
	Alias              types.String `tfsdk:"alias"`
	FileData           types.String `tfsdk:"file_data"`
	Expires            types.Int64  `tfsdk:"expires"`
	IssuerDN           types.String `tfsdk:"issuer_dn"`
	MD5Sum             types.String `tfsdk:"md5sum"`
	SerialNumber       types.String `tfsdk:"serial_number"`
	SHA1Sum            types.String `tfsdk:"sha1sum"`
	SignatureAlgorithm types.String `tfsdk:"signature_algorithm"`
	Status             types.String `tfsdk:"status"`
	SubjectCN          types.String `tfsdk:"subject_cn"`
	SubjectDN          types.String `tfsdk:"subject_dn"`
	ValidFrom          types.Int64  `tfsdk:"valid_from"`
}
type certificateAPIModel struct {
	ID                 json.RawMessage `json:"id,omitempty"`
	Alias              string          `json:"alias"`
	FileData           string          `json:"fileData,omitempty"`
	Expires            json.RawMessage `json:"expires,omitempty"`
	IssuerDN           string          `json:"issuerDn,omitempty"`
	MD5Sum             string          `json:"md5sum,omitempty"`
	SerialNumber       string          `json:"serialNumber,omitempty"`
	SHA1Sum            string          `json:"sha1sum,omitempty"`
	SignatureAlgorithm string          `json:"signatureAlgorithm,omitempty"`
	Status             string          `json:"status,omitempty"`
	SubjectCN          string          `json:"subjectCn,omitempty"`
	SubjectDN          string          `json:"subjectDn,omitempty"`
	ValidFrom          json.RawMessage `json:"validFrom,omitempty"`
}

func NewCertificateResource() resource.Resource { return &certificateResource{} }
func (r *certificateResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_certificate"
}
func (r *certificateResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess trusted X.509 certificate.", Attributes: map[string]schema.Attribute{
		"id": schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}}, "alias": schema.StringAttribute{Required: true}, "file_data": schema.StringAttribute{Required: true, Sensitive: true}, "expires": schema.Int64Attribute{Computed: true}, "issuer_dn": schema.StringAttribute{Computed: true}, "md5sum": schema.StringAttribute{Computed: true}, "serial_number": schema.StringAttribute{Computed: true}, "sha1sum": schema.StringAttribute{Computed: true}, "signature_algorithm": schema.StringAttribute{Computed: true}, "status": schema.StringAttribute{Computed: true}, "subject_cn": schema.StringAttribute{Computed: true}, "subject_dn": schema.StringAttribute{Computed: true}, "valid_from": schema.Int64Attribute{Computed: true},
	}}
}
func (r *certificateResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *certificateResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan certificateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI()
	var result certificateAPIModel
	if err := r.client.Create(ctx, "certificates", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "certificate", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *certificateResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state certificateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result certificateAPIModel
	if err := r.client.Read(ctx, "certificates", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("certificate", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	result.FileData = ""
	result.fromStateFile(&state)
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *certificateResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan certificateModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI()
	var result certificateAPIModel
	if err := r.client.Update(ctx, "certificates", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "certificate", err)...)
		return
	}
	result.fromStateFile(&plan)
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *certificateResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state certificateModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "certificates", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		// During certificate rotation PingAccess can process the trust-group
		// update after Terraform schedules deletion of the old certificate.
		// Leave the still-referenced certificate in PingAccess; the group update
		// will detach it and a later cleanup can remove the orphan safely.
		if isCertificateInUse(err) {
			resp.Diagnostics.AddWarning("Certificate deletion deferred", "PingAccess still references this certificate from a trusted certificate group; it was left in place for safe rotation.")
			return
		}
		resp.Diagnostics.Append(operationError("delete", "certificate", err)...)
	}
}

func isCertificateInUse(err error) bool {
	apiErr, ok := err.(*client.APIError)
	return ok && apiErr.StatusCode == 422 && strings.Contains(strings.ToLower(apiErr.Body), "trusted certificate group") && strings.Contains(strings.ToLower(apiErr.Body), "cannot be deleted")
}
func (r *certificateResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}
func (m certificateModel) toAPI() certificateAPIModel {
	return certificateAPIModel{Alias: m.Alias.ValueString(), FileData: m.FileData.ValueString(), ID: json.RawMessage("0")}
}
func (m *certificateModel) fromAPI(api certificateAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Alias = types.StringValue(api.Alias)
	m.Expires = types.Int64Value(rawInt(api.Expires))
	m.IssuerDN = types.StringValue(api.IssuerDN)
	m.MD5Sum = types.StringValue(api.MD5Sum)
	m.SerialNumber = types.StringValue(api.SerialNumber)
	m.SHA1Sum = types.StringValue(api.SHA1Sum)
	m.SignatureAlgorithm = types.StringValue(api.SignatureAlgorithm)
	m.Status = types.StringValue(api.Status)
	m.SubjectCN = types.StringValue(api.SubjectCN)
	m.SubjectDN = types.StringValue(api.SubjectDN)
	m.ValidFrom = types.Int64Value(rawInt(api.ValidFrom))
}
func (a *certificateAPIModel) fromStateFile(state *certificateModel) {
	if a.FileData == "" && !state.FileData.IsNull() && !state.FileData.IsUnknown() {
		a.FileData = state.FileData.ValueString()
	}
}
func rawInt(raw json.RawMessage) int64 {
	if len(raw) == 0 {
		return 0
	}
	var n int64
	if json.Unmarshal(raw, &n) == nil {
		return n
	}
	var s string
	if json.Unmarshal(raw, &s) == nil {
		n, _ = strconv.ParseInt(s, 10, 64)
		return n
	}
	var f float64
	if json.Unmarshal(raw, &f) == nil {
		return int64(f)
	}
	return 0
}

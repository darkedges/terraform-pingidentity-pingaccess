package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

type keyPairCSRResource struct{ client *client.Client }

type keyPairCSRModel struct {
	ID                 types.String `tfsdk:"id"`
	KeyPairID          types.String `tfsdk:"key_pair_id"`
	FileData           types.String `tfsdk:"file_data"`
	HSMProviderID      types.Int64  `tfsdk:"hsm_provider_id"`
	TrustedCertGroupID types.Int64  `tfsdk:"trusted_cert_group_id"`
	ChainCertificates  types.List   `tfsdk:"chain_certificates"`
	Result             types.String `tfsdk:"result"`
}

var (
	_ resource.Resource                = (*keyPairCSRResource)(nil)
	_ resource.ResourceWithConfigure   = (*keyPairCSRResource)(nil)
	_ resource.ResourceWithImportState = (*keyPairCSRResource)(nil)
)

func NewKeyPairCSRResource() resource.Resource { return &keyPairCSRResource{} }

func (r *keyPairCSRResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = "pingaccess_key_pair_csr_response"
}

func (r *keyPairCSRResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Imports a signed CSR response into a PingAccess key pair.", Attributes: map[string]schema.Attribute{
		"id":                    schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"key_pair_id":           schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"file_data":             schema.StringAttribute{Required: true, Sensitive: true},
		"hsm_provider_id":       schema.Int64Attribute{Optional: true},
		"trusted_cert_group_id": schema.Int64Attribute{Optional: true},
		"chain_certificates":    schema.ListAttribute{Optional: true, ElementType: types.StringType},
		"result":                schema.StringAttribute{Computed: true, Sensitive: true},
	}}
}

func (r *keyPairCSRResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *keyPairCSRResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyPairCSRModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, "POST", &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *keyPairCSRResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyPairCSRModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *keyPairCSRResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan keyPairCSRModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.apply(ctx, "PUT", &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *keyPairCSRResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *keyPairCSRResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	if req.ID == "" {
		resp.Diagnostics.AddError("Invalid import ID", "Expected a key pair ID.")
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("key_pair_id"), req.ID)...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), req.ID+"/csr-response")...)
}

func (r *keyPairCSRResource) apply(ctx context.Context, method string, model *keyPairCSRModel, diagnostics *diag.Diagnostics) {
	chains := []string{}
	if !model.ChainCertificates.IsNull() && !model.ChainCertificates.IsUnknown() {
		diagnostics.Append(model.ChainCertificates.ElementsAs(ctx, &chains, false)...)
	}
	body := map[string]any{
		"fileData": model.FileData.ValueString(), "hsmProviderId": model.HSMProviderID.ValueInt64(),
		"trustedCertGroupId": model.TrustedCertGroupID.ValueInt64(), "chainCertificates": chains,
	}
	endpoint := fmt.Sprintf("keyPairs/%s/csr", url.PathEscape(model.KeyPairID.ValueString()))
	var result any
	if err := r.client.Do(ctx, method, endpoint, body, &result); err != nil {
		diagnostics.Append(operationError("import CSR response", "key pair", err)...)
		return
	}
	encoded, _ := json.Marshal(result)
	model.ID = types.StringValue(model.KeyPairID.ValueString() + "/csr-response")
	model.Result = types.StringValue(string(encoded))
}

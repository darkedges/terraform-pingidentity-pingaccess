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

type keyPairExportResource struct {
	client      *client.Client
	typeName    string
	suffix      string
	description string
}

type keyPairExportModel struct {
	ID        types.String `tfsdk:"id"`
	KeyPairID types.String `tfsdk:"key_pair_id"`
	Password  types.String `tfsdk:"password"`
	Data      types.String `tfsdk:"data"`
}

var (
	_ resource.Resource                = (*keyPairExportResource)(nil)
	_ resource.ResourceWithConfigure   = (*keyPairExportResource)(nil)
	_ resource.ResourceWithImportState = (*keyPairExportResource)(nil)
)

func newKeyPairExportResource(typeName, suffix, description string) resource.Resource {
	return &keyPairExportResource{typeName: typeName, suffix: suffix, description: description}
}

func NewKeyPairPEMExportResource() resource.Resource {
	return newKeyPairExportResource("pingaccess_key_pair_pem_export", "pem", "Exports a PingAccess key pair as encrypted PEM data.")
}

func NewKeyPairPKCS12ExportResource() resource.Resource {
	return newKeyPairExportResource("pingaccess_key_pair_pkcs12_export", "pkcs12", "Exports a PingAccess key pair as a password-protected PKCS#12 archive.")
}

func (r *keyPairExportResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.typeName
}

func (r *keyPairExportResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: r.description, Attributes: map[string]schema.Attribute{
		"id":          schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"key_pair_id": schema.StringAttribute{Required: true, MarkdownDescription: "ID of the key pair to export."},
		"password":    schema.StringAttribute{Required: true, Sensitive: true, MarkdownDescription: "Password protecting the exported private key."},
		"data":        schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Raw exported artifact returned by PingAccess."},
	}}
}

func (r *keyPairExportResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *keyPairExportResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan keyPairExportModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.export(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *keyPairExportResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state keyPairExportModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *keyPairExportResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan keyPairExportModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.export(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *keyPairExportResource) Delete(_ context.Context, _ resource.DeleteRequest, _ *resource.DeleteResponse) {
}

func (r *keyPairExportResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (r *keyPairExportResource) export(ctx context.Context, model *keyPairExportModel, diagnostics *diag.Diagnostics) {
	endpoint := fmt.Sprintf("keyPairs/%s/%s", url.PathEscape(model.KeyPairID.ValueString()), r.suffix)
	body := map[string]any{"password": map[string]any{"value": model.Password.ValueString()}}
	var result any
	if err := r.client.Do(ctx, "POST", endpoint, body, &result); err != nil {
		diagnostics.Append(operationError("export", r.typeName, err)...)
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		diagnostics.AddError("Unable to encode key-pair export", err.Error())
		return
	}
	model.ID = types.StringValue(r.typeName + "/" + model.KeyPairID.ValueString())
	model.Data = types.StringValue(string(encoded))
}

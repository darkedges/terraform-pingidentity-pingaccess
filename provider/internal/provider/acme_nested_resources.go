package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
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

type acmeNestedResource struct {
	client      *client.Client
	typeName    string
	description string
	kind        string
}

type acmeNestedModel struct {
	ID            types.String `tfsdk:"id"`
	AcmeServerID  types.String `tfsdk:"acme_server_id"`
	AcmeAccountID types.String `tfsdk:"acme_account_id"`
	Configuration types.String `tfsdk:"configuration"`
}

var (
	_ resource.Resource                = (*acmeNestedResource)(nil)
	_ resource.ResourceWithConfigure   = (*acmeNestedResource)(nil)
	_ resource.ResourceWithImportState = (*acmeNestedResource)(nil)
)

func NewAcmeAccountResource() resource.Resource {
	return &acmeNestedResource{typeName: "pingaccess_acme_account", description: "An ACME account associated with a PingAccess ACME server.", kind: "account"}
}

func NewAcmeCertificateRequestResource() resource.Resource {
	return &acmeNestedResource{typeName: "pingaccess_acme_certificate_request", description: "An ACME certificate request associated with a PingAccess account.", kind: "certificate_request"}
}

func (r *acmeNestedResource) Metadata(_ context.Context, _ resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = r.typeName
}

func (r *acmeNestedResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	attrs := map[string]schema.Attribute{
		"id":             schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"acme_server_id": schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}},
		"configuration":  schema.StringAttribute{Required: true, Sensitive: r.kind == "account", PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}, MarkdownDescription: "Complete PingAccess API object encoded as JSON."},
	}
	if r.kind == "certificate_request" {
		attrs["acme_account_id"] = schema.StringAttribute{Required: true, PlanModifiers: []planmodifier.String{stringplanmodifier.RequiresReplace()}}
	}
	resp.Schema = schema.Schema{MarkdownDescription: r.description, Attributes: attrs}
}

func (r *acmeNestedResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *acmeNestedResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan acmeNestedModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	r.create(ctx, &plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *acmeNestedResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state acmeNestedModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := r.itemEndpoint(&state)
	var result map[string]any
	if err := r.client.Do(ctx, "GET", endpoint, nil, &result); err != nil {
		resp.Diagnostics.Append(readNotFound(r.typeName, err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.Configuration = jsonConfiguration(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *acmeNestedResource) Update(_ context.Context, _ resource.UpdateRequest, resp *resource.UpdateResponse) {
	resp.Diagnostics.AddError("Unsupported ACME operation", "PingAccess exposes ACME accounts and certificate requests as create/read/delete resources; changes require replacement.")
}

func (r *acmeNestedResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state acmeNestedModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Do(ctx, "DELETE", r.itemEndpoint(&state), nil, nil); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", r.typeName, err)...)
	}
}

func (r *acmeNestedResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	parts := strings.Split(req.ID, "/")
	if r.kind == "account" {
		if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
			resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected <acme_server_id>/<acme_account_id>, got %q.", req.ID))
			return
		}
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("acme_server_id"), parts[0])...)
		resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[1])...)
		return
	}
	if len(parts) != 3 || parts[0] == "" || parts[1] == "" || parts[2] == "" {
		resp.Diagnostics.AddError("Invalid import ID", fmt.Sprintf("Expected <acme_server_id>/<acme_account_id>/<request_id>, got %q.", req.ID))
		return
	}
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("acme_server_id"), parts[0])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("acme_account_id"), parts[1])...)
	resp.Diagnostics.Append(resp.State.SetAttribute(ctx, path.Root("id"), parts[2])...)
}

func (r *acmeNestedResource) create(ctx context.Context, model *acmeNestedModel, diagnostics *diag.Diagnostics) {
	body, err := decodeGenericConfiguration(model.Configuration.ValueString())
	if err != nil {
		diagnostics.AddError("Invalid API configuration", err.Error())
		return
	}
	endpoint := fmt.Sprintf("acme/servers/%s/accounts", url.PathEscape(model.AcmeServerID.ValueString()))
	if r.kind == "certificate_request" {
		endpoint += "/" + url.PathEscape(model.AcmeAccountID.ValueString()) + "/certificateRequests"
	}
	var result map[string]any
	if err := r.client.Do(ctx, "POST", endpoint, body, &result); err != nil {
		diagnostics.Append(operationError("create", r.typeName, err)...)
		return
	}
	model.ID = types.StringValue(apiID(mustJSON(result["id"])))
	model.Configuration = jsonConfiguration(result)
}

func (r *acmeNestedResource) itemEndpoint(model *acmeNestedModel) string {
	endpoint := fmt.Sprintf("acme/servers/%s/accounts/%s", url.PathEscape(model.AcmeServerID.ValueString()), url.PathEscape(model.ID.ValueString()))
	if r.kind == "certificate_request" {
		endpoint = fmt.Sprintf("acme/servers/%s/accounts/%s/certificateRequests/%s", url.PathEscape(model.AcmeServerID.ValueString()), url.PathEscape(model.AcmeAccountID.ValueString()), url.PathEscape(model.ID.ValueString()))
	}
	return endpoint
}

func jsonConfiguration(value map[string]any) types.String {
	encoded, _ := json.Marshal(value)
	return types.StringValue(string(encoded))
}

func mustJSON(value any) []byte {
	encoded, _ := json.Marshal(value)
	return encoded
}

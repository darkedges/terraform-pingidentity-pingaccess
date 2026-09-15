package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*sharedSecretResource)(nil)
	_ resource.ResourceWithConfigure   = (*sharedSecretResource)(nil)
	_ resource.ResourceWithImportState = (*sharedSecretResource)(nil)
)

type sharedSecretResource struct{ client *client.Client }

type sharedSecretModel struct {
	ID      types.String `tfsdk:"id"`
	Created types.String `tfsdk:"created"`
	Secret  types.String `tfsdk:"secret"`
}

type sharedSecretAPIModel struct {
	ID      json.RawMessage      `json:"id,omitempty"`
	Created json.RawMessage      `json:"created,omitempty"`
	Secret  *hiddenFieldAPIModel `json:"secret"`
}

func NewSharedSecretResource() resource.Resource { return &sharedSecretResource{} }

func (r *sharedSecretResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_shared_secret"
}

func (r *sharedSecretResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess shared secret.", Attributes: map[string]schema.Attribute{
		"id":      schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"created": schema.StringAttribute{Computed: true},
		"secret":  schema.StringAttribute{Required: true, Sensitive: true},
	}}
}

func (r *sharedSecretResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *sharedSecretResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan sharedSecretModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result sharedSecretAPIModel
	if err := r.client.Create(ctx, "sharedSecrets", plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "shared secret", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *sharedSecretResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state sharedSecretModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result sharedSecretAPIModel
	if err := r.client.Read(ctx, "sharedSecrets", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("shared secret", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *sharedSecretResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan sharedSecretModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result sharedSecretAPIModel
	if err := r.client.Update(ctx, "sharedSecrets", plan.ID.ValueString(), plan.toAPI(), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "shared secret", err)...)
		return
	}
	plan.fromAPI(result)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *sharedSecretResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state sharedSecretModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "sharedSecrets", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "shared secret", err)...)
	}
}

func (r *sharedSecretResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m sharedSecretModel) toAPI() sharedSecretAPIModel {
	return sharedSecretAPIModel{Secret: &hiddenFieldAPIModel{Value: m.Secret.ValueString()}}
}

func (m *sharedSecretModel) fromAPI(api sharedSecretAPIModel) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Created = types.StringValue(rawString(api.Created))
	if api.Secret != nil && api.Secret.Value != "" {
		m.Secret = types.StringValue(api.Secret.Value)
	}
}

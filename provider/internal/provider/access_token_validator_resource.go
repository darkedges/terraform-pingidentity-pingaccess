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
	_ resource.Resource                = (*accessTokenValidatorResource)(nil)
	_ resource.ResourceWithConfigure   = (*accessTokenValidatorResource)(nil)
	_ resource.ResourceWithImportState = (*accessTokenValidatorResource)(nil)
)

type accessTokenValidatorResource struct{ client *client.Client }

type accessTokenValidatorModel struct {
	ID            types.String  `tfsdk:"id"`
	Name          types.String  `tfsdk:"name"`
	ClassName     types.String  `tfsdk:"class_name"`
	Configuration types.Dynamic `tfsdk:"configuration"`
}

type accessTokenValidatorAPIModel struct {
	ID            json.RawMessage `json:"id,omitempty"`
	Name          string          `json:"name"`
	ClassName     string          `json:"className"`
	Configuration map[string]any  `json:"configuration"`
}

func NewAccessTokenValidatorResource() resource.Resource { return &accessTokenValidatorResource{} }
func (r *accessTokenValidatorResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_access_token_validator"
}
func (r *accessTokenValidatorResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess access-token validator. Configuration accepts either an HCL object or a JSON string for compatibility with iwarapter/pingaccess v0.11.1.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":          schema.StringAttribute{Required: true},
		"class_name":    schema.StringAttribute{Required: true},
		"configuration": schema.DynamicAttribute{Required: true},
	}}
}
func (r *accessTokenValidatorResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *accessTokenValidatorResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan accessTokenValidatorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	configuration, err := dynamicObjectToGo(ctx, plan.Configuration)
	if err != nil {
		resp.Diagnostics.AddError("Invalid access-token validator configuration", err.Error())
		return
	}
	body := accessTokenValidatorAPIModel{Name: plan.Name.ValueString(), ClassName: plan.ClassName.ValueString(), Configuration: configuration}
	var result accessTokenValidatorAPIModel
	if err := r.client.Create(ctx, "accessTokenValidators", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "access-token validator", err)...)
		return
	}
	plan.ID = types.StringValue(apiID(result.ID))
	plan.Name = types.StringValue(result.Name)
	plan.ClassName = types.StringValue(result.ClassName)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *accessTokenValidatorResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state accessTokenValidatorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result accessTokenValidatorAPIModel
	if err := r.client.Read(ctx, "accessTokenValidators", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("access-token validator", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.ID = types.StringValue(apiID(result.ID))
	state.Name = types.StringValue(result.Name)
	state.ClassName = types.StringValue(result.ClassName)
	if state.Configuration.IsNull() || state.Configuration.IsUnknown() {
		state.Configuration, _ = dynamicJSONValue(result.Configuration)
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *accessTokenValidatorResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan accessTokenValidatorModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	configuration, err := dynamicObjectToGo(ctx, plan.Configuration)
	if err != nil {
		resp.Diagnostics.AddError("Invalid access-token validator configuration", err.Error())
		return
	}
	body := accessTokenValidatorAPIModel{Name: plan.Name.ValueString(), ClassName: plan.ClassName.ValueString(), Configuration: configuration}
	var result accessTokenValidatorAPIModel
	if err := r.client.Update(ctx, "accessTokenValidators", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "access-token validator", err)...)
		return
	}
	plan.ID = types.StringValue(apiID(result.ID))
	plan.Name = types.StringValue(result.Name)
	plan.ClassName = types.StringValue(result.ClassName)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *accessTokenValidatorResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state accessTokenValidatorModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "accessTokenValidators", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "access-token validator", err)...)
	}
}
func (r *accessTokenValidatorResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

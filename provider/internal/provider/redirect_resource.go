package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/attr"
	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/path"
	"github.com/hashicorp/terraform-plugin-framework/resource"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/int64default"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/planmodifier"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringdefault"
	"github.com/hashicorp/terraform-plugin-framework/resource/schema/stringplanmodifier"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ resource.Resource                = (*redirectResource)(nil)
	_ resource.ResourceWithConfigure   = (*redirectResource)(nil)
	_ resource.ResourceWithImportState = (*redirectResource)(nil)
)

type redirectResource struct{ client *client.Client }

type redirectHostPortModel struct {
	Host types.String `tfsdk:"host"`
	Port types.Int64  `tfsdk:"port"`
}

type redirectTargetModel struct {
	Host   types.String `tfsdk:"host"`
	Port   types.Int64  `tfsdk:"port"`
	Secure types.Bool   `tfsdk:"secure"`
}

type redirectModel struct {
	ID           types.String `tfsdk:"id"`
	Source       types.List   `tfsdk:"source"`
	Target       types.List   `tfsdk:"target"`
	ResponseCode types.Int64  `tfsdk:"response_code"`
	AuditLevel   types.String `tfsdk:"audit_level"`
}

type redirectHostPortAPIModel struct {
	Host string `json:"host"`
	Port int64  `json:"port"`
}

type redirectTargetAPIModel struct {
	Host   string `json:"host"`
	Port   int64  `json:"port"`
	Secure bool   `json:"secure"`
}

type redirectAPIModel struct {
	ID           json.RawMessage           `json:"id,omitempty"`
	Source       *redirectHostPortAPIModel `json:"source,omitempty"`
	Target       *redirectTargetAPIModel   `json:"target,omitempty"`
	ResponseCode int64                     `json:"responseCode,omitempty"`
	AuditLevel   string                    `json:"auditLevel,omitempty"`
}

func NewRedirectResource() resource.Resource { return &redirectResource{} }

func (r *redirectResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_redirect"
}

func (r *redirectResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	source := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"host": schema.StringAttribute{Required: true}, "port": schema.Int64Attribute{Required: true},
	}}}
	target := schema.ListNestedBlock{NestedObject: schema.NestedBlockObject{Attributes: map[string]schema.Attribute{
		"host": schema.StringAttribute{Required: true}, "port": schema.Int64Attribute{Required: true}, "secure": schema.BoolAttribute{Required: true},
	}}}
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess host redirect.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"response_code": schema.Int64Attribute{Optional: true, Computed: true, Default: int64default.StaticInt64(302)},
		"audit_level":   schema.StringAttribute{Optional: true, Computed: true, Default: stringdefault.StaticString("ON")},
	}, Blocks: map[string]schema.Block{"source": source, "target": target}}
}

func (r *redirectResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *redirectResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan redirectModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result redirectAPIModel
	if err := r.client.Create(ctx, "redirects", plan.toAPI(ctx, &resp.Diagnostics), &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "redirect", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *redirectResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state redirectModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result redirectAPIModel
	if err := r.client.Read(ctx, "redirects", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("redirect", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *redirectResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan redirectModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result redirectAPIModel
	if err := r.client.Update(ctx, "redirects", plan.ID.ValueString(), plan.toAPI(ctx, &resp.Diagnostics), &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "redirect", err)...)
		return
	}
	plan.fromAPI(ctx, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *redirectResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state redirectModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "redirects", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "redirect", err)...)
	}
}

func (r *redirectResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func redirectHostPortObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{"host": types.StringType, "port": types.Int64Type}}
}
func redirectTargetObjectType() types.ObjectType {
	return types.ObjectType{AttrTypes: map[string]attr.Type{"host": types.StringType, "port": types.Int64Type, "secure": types.BoolType}}
}

func (m redirectModel) toAPI(ctx context.Context, diagnostics *diag.Diagnostics) redirectAPIModel {
	result := redirectAPIModel{ResponseCode: m.ResponseCode.ValueInt64(), AuditLevel: m.AuditLevel.ValueString()}
	if !m.Source.IsNull() && !m.Source.IsUnknown() {
		var values []redirectHostPortModel
		diagnostics.Append(m.Source.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			result.Source = &redirectHostPortAPIModel{Host: values[0].Host.ValueString(), Port: values[0].Port.ValueInt64()}
		}
	}
	if !m.Target.IsNull() && !m.Target.IsUnknown() {
		var values []redirectTargetModel
		diagnostics.Append(m.Target.ElementsAs(ctx, &values, false)...)
		if len(values) > 0 {
			result.Target = &redirectTargetAPIModel{Host: values[0].Host.ValueString(), Port: values[0].Port.ValueInt64(), Secure: values[0].Secure.ValueBool()}
		}
	}
	return result
}

func (m *redirectModel) fromAPI(ctx context.Context, api redirectAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ResponseCode = types.Int64Value(api.ResponseCode)
	m.AuditLevel = types.StringValue(api.AuditLevel)
	if api.Source != nil {
		m.Source, _ = types.ListValueFrom(ctx, redirectHostPortObjectType(), []redirectHostPortModel{{Host: types.StringValue(api.Source.Host), Port: types.Int64Value(api.Source.Port)}})
	} else {
		m.Source = types.ListNull(redirectHostPortObjectType())
	}
	if api.Target != nil {
		m.Target, _ = types.ListValueFrom(ctx, redirectTargetObjectType(), []redirectTargetModel{{Host: types.StringValue(api.Target.Host), Port: types.Int64Value(api.Target.Port), Secure: types.BoolValue(api.Target.Secure)}})
	} else {
		m.Target = types.ListNull(redirectTargetObjectType())
	}
}

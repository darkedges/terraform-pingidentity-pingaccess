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
	_ resource.Resource                = (*notificationPublisherResource)(nil)
	_ resource.ResourceWithConfigure   = (*notificationPublisherResource)(nil)
	_ resource.ResourceWithImportState = (*notificationPublisherResource)(nil)
)

type notificationPublisherResource struct{ client *client.Client }

type notificationPublisherModel struct {
	ID            types.String `tfsdk:"id"`
	ClassName     types.String `tfsdk:"class_name"`
	Name          types.String `tfsdk:"name"`
	Configuration types.String `tfsdk:"configuration"`
}

type notificationPublisherAPIModel struct {
	ID            json.RawMessage `json:"id,omitempty"`
	ClassName     string          `json:"className"`
	Name          string          `json:"name"`
	Configuration map[string]any  `json:"configuration"`
}

func NewNotificationPublisherResource() resource.Resource { return &notificationPublisherResource{} }

func (r *notificationPublisherResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_notification_publisher"
}

func (r *notificationPublisherResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess notification publisher plugin.", Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"class_name":    schema.StringAttribute{Required: true},
		"name":          schema.StringAttribute{Required: true},
		"configuration": schema.StringAttribute{Required: true},
	}}
}

func (r *notificationPublisherResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *notificationPublisherResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan notificationPublisherModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result notificationPublisherAPIModel
	if err := r.client.Create(ctx, "notificationPublishers", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "notification publisher", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *notificationPublisherResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state notificationPublisherModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result notificationPublisherAPIModel
	if err := r.client.Read(ctx, "notificationPublishers", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("notification publisher", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *notificationPublisherResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan notificationPublisherModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result notificationPublisherAPIModel
	if err := r.client.Update(ctx, "notificationPublishers", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "notification publisher", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *notificationPublisherResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state notificationPublisherModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "notificationPublishers", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "notification publisher", err)...)
	}
}

func (r *notificationPublisherResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m notificationPublisherModel) toAPI(diagnostics interface{ AddError(string, string) }) notificationPublisherAPIModel {
	var configuration map[string]any
	if err := json.Unmarshal([]byte(m.Configuration.ValueString()), &configuration); err != nil {
		diagnostics.AddError("Invalid notification publisher configuration", "configuration must be a JSON object: "+err.Error())
	}
	return notificationPublisherAPIModel{ClassName: m.ClassName.ValueString(), Name: m.Name.ValueString(), Configuration: configuration}
}

func (m *notificationPublisherModel) fromAPI(api notificationPublisherAPIModel, diagnostics interface{ AddError(string, string) }) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ClassName = types.StringValue(api.ClassName)
	m.Name = types.StringValue(api.Name)
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		encoded, err := json.Marshal(api.Configuration)
		if err != nil {
			diagnostics.AddError("Unable to encode notification publisher configuration", err.Error())
		} else {
			m.Configuration = types.StringValue(string(encoded))
		}
	}
}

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

type highAvailabilityModel struct {
	ID            types.String `tfsdk:"id"`
	ClassName     types.String `tfsdk:"class_name"`
	Name          types.String `tfsdk:"name"`
	Configuration types.String `tfsdk:"configuration"`
}

type highAvailabilityAPIModel struct {
	ID            json.RawMessage `json:"id,omitempty"`
	ClassName     string          `json:"className"`
	Name          string          `json:"name"`
	Configuration map[string]any  `json:"configuration"`
}

func highAvailabilitySchema(description string) schema.Schema {
	return schema.Schema{MarkdownDescription: description, Attributes: map[string]schema.Attribute{
		"id":            schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"class_name":    schema.StringAttribute{Required: true},
		"name":          schema.StringAttribute{Required: true},
		"configuration": schema.StringAttribute{Required: true},
	}}
}

func highAvailabilityToAPI(m highAvailabilityModel, diagnostics interface{ AddError(string, string) }) highAvailabilityAPIModel {
	var configuration map[string]any
	if err := json.Unmarshal([]byte(m.Configuration.ValueString()), &configuration); err != nil {
		diagnostics.AddError("Invalid high-availability configuration", "configuration must be a JSON object: "+err.Error())
	}
	return highAvailabilityAPIModel{ClassName: m.ClassName.ValueString(), Name: m.Name.ValueString(), Configuration: configuration}
}

func highAvailabilityFromAPI(m *highAvailabilityModel, api highAvailabilityAPIModel, diagnostics interface{ AddError(string, string) }) {
	m.ID = types.StringValue(apiID(api.ID))
	m.ClassName = types.StringValue(api.ClassName)
	m.Name = types.StringValue(api.Name)
	// Configuration may contain concealed fields. Keep configured JSON on refresh.
	if m.Configuration.IsNull() || m.Configuration.IsUnknown() {
		encoded, err := json.Marshal(api.Configuration)
		if err != nil {
			diagnostics.AddError("Unable to encode high-availability configuration", err.Error())
		} else {
			m.Configuration = types.StringValue(string(encoded))
		}
	}
}

type availabilityProfileResource struct{ client *client.Client }

var (
	_ resource.Resource                = (*availabilityProfileResource)(nil)
	_ resource.ResourceWithConfigure   = (*availabilityProfileResource)(nil)
	_ resource.ResourceWithImportState = (*availabilityProfileResource)(nil)
)

func NewAvailabilityProfileResource() resource.Resource { return &availabilityProfileResource{} }
func (r *availabilityProfileResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_availability_profile"
}
func (r *availabilityProfileResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = highAvailabilitySchema("A PingAccess high-availability availability profile.")
}
func (r *availabilityProfileResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *availabilityProfileResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan highAvailabilityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := highAvailabilityToAPI(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result highAvailabilityAPIModel
	if err := r.client.Create(ctx, "highAvailability/availabilityProfiles", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "availability profile", err)...)
		return
	}
	highAvailabilityFromAPI(&plan, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *availabilityProfileResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state highAvailabilityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result highAvailabilityAPIModel
	if err := r.client.Read(ctx, "highAvailability/availabilityProfiles", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("availability profile", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	highAvailabilityFromAPI(&state, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *availabilityProfileResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan highAvailabilityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := highAvailabilityToAPI(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result highAvailabilityAPIModel
	if err := r.client.Update(ctx, "highAvailability/availabilityProfiles", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "availability profile", err)...)
		return
	}
	highAvailabilityFromAPI(&plan, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *availabilityProfileResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state highAvailabilityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "highAvailability/availabilityProfiles", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "availability profile", err)...)
	}
}
func (r *availabilityProfileResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

type loadBalancingStrategyResource struct{ client *client.Client }

var (
	_ resource.Resource                = (*loadBalancingStrategyResource)(nil)
	_ resource.ResourceWithConfigure   = (*loadBalancingStrategyResource)(nil)
	_ resource.ResourceWithImportState = (*loadBalancingStrategyResource)(nil)
)

func NewLoadBalancingStrategyResource() resource.Resource { return &loadBalancingStrategyResource{} }
func (r *loadBalancingStrategyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_load_balancing_strategy"
}
func (r *loadBalancingStrategyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = highAvailabilitySchema("A PingAccess high-availability load-balancing strategy.")
}
func (r *loadBalancingStrategyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (r *loadBalancingStrategyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan highAvailabilityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := highAvailabilityToAPI(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result highAvailabilityAPIModel
	if err := r.client.Create(ctx, "highAvailability/loadBalancingStrategies", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "load-balancing strategy", err)...)
		return
	}
	highAvailabilityFromAPI(&plan, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *loadBalancingStrategyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state highAvailabilityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result highAvailabilityAPIModel
	if err := r.client.Read(ctx, "highAvailability/loadBalancingStrategies", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("load-balancing strategy", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	highAvailabilityFromAPI(&state, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}
func (r *loadBalancingStrategyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan highAvailabilityModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := highAvailabilityToAPI(plan, &resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result highAvailabilityAPIModel
	if err := r.client.Update(ctx, "highAvailability/loadBalancingStrategies", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "load-balancing strategy", err)...)
		return
	}
	highAvailabilityFromAPI(&plan, result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}
func (r *loadBalancingStrategyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state highAvailabilityModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "highAvailability/loadBalancingStrategies", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "load-balancing strategy", err)...)
	}
}
func (r *loadBalancingStrategyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

package provider

import (
	"context"
	"encoding/json"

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
	_ resource.Resource                = (*authenticationChallengePolicyResource)(nil)
	_ resource.ResourceWithConfigure   = (*authenticationChallengePolicyResource)(nil)
	_ resource.ResourceWithImportState = (*authenticationChallengePolicyResource)(nil)
)

type authenticationChallengePolicyResource struct{ client *client.Client }

type authenticationChallengePolicyModel struct {
	ID                       types.String `tfsdk:"id"`
	Name                     types.String `tfsdk:"name"`
	Description              types.String `tfsdk:"description"`
	System                   types.Bool   `tfsdk:"system"`
	ChallengeResponseChain   types.String `tfsdk:"challenge_response_chain"`
	DefaultChallengeResponse types.String `tfsdk:"default_challenge_response"`
}

type authenticationChallengePolicyAPIModel struct {
	ID                       json.RawMessage `json:"id,omitempty"`
	Name                     string          `json:"name"`
	Description              string          `json:"description,omitempty"`
	System                   bool            `json:"system,omitempty"`
	ChallengeResponseChain   json.RawMessage `json:"challengeResponseChain"`
	DefaultChallengeResponse json.RawMessage `json:"defaultChallengeResponse"`
}

func NewAuthenticationChallengePolicyResource() resource.Resource {
	return &authenticationChallengePolicyResource{}
}

func (r *authenticationChallengePolicyResource) Metadata(_ context.Context, req resource.MetadataRequest, resp *resource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_authentication_challenge_policy"
}

func (r *authenticationChallengePolicyResource) Schema(_ context.Context, _ resource.SchemaRequest, resp *resource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess authentication challenge policy.", Attributes: map[string]schema.Attribute{
		"id":                         schema.StringAttribute{Computed: true, PlanModifiers: []planmodifier.String{stringplanmodifier.UseStateForUnknown()}},
		"name":                       schema.StringAttribute{Required: true},
		"description":                schema.StringAttribute{Optional: true},
		"system":                     schema.BoolAttribute{Computed: true},
		"challenge_response_chain":   schema.StringAttribute{Required: true, MarkdownDescription: "Ordered challenge-response mappings encoded as a JSON array."},
		"default_challenge_response": schema.StringAttribute{Required: true, MarkdownDescription: "Default challenge response encoded as a JSON object."},
	}}
}

func (r *authenticationChallengePolicyResource) Configure(_ context.Context, req resource.ConfigureRequest, resp *resource.ConfigureResponse) {
	r.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (r *authenticationChallengePolicyResource) Create(ctx context.Context, req resource.CreateRequest, resp *resource.CreateResponse) {
	var plan authenticationChallengePolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authenticationChallengePolicyAPIModel
	if err := r.client.Create(ctx, "authenticationChallengePolicies", body, &result); err != nil {
		resp.Diagnostics.Append(operationError("create", "authentication challenge policy", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *authenticationChallengePolicyResource) Read(ctx context.Context, req resource.ReadRequest, resp *resource.ReadResponse) {
	var state authenticationChallengePolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authenticationChallengePolicyAPIModel
	if err := r.client.Read(ctx, "authenticationChallengePolicies", state.ID.ValueString(), &result); err != nil {
		resp.Diagnostics.Append(readNotFound("authentication challenge policy", err, func() { resp.State.RemoveResource(ctx) })...)
		return
	}
	state.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (r *authenticationChallengePolicyResource) Update(ctx context.Context, req resource.UpdateRequest, resp *resource.UpdateResponse) {
	var plan authenticationChallengePolicyModel
	resp.Diagnostics.Append(req.Plan.Get(ctx, &plan)...)
	if resp.Diagnostics.HasError() {
		return
	}
	body := plan.toAPI(&resp.Diagnostics)
	if resp.Diagnostics.HasError() {
		return
	}
	var result authenticationChallengePolicyAPIModel
	if err := r.client.Update(ctx, "authenticationChallengePolicies", plan.ID.ValueString(), body, &result); err != nil {
		resp.Diagnostics.Append(operationError("update", "authentication challenge policy", err)...)
		return
	}
	plan.fromAPI(result, &resp.Diagnostics)
	resp.Diagnostics.Append(resp.State.Set(ctx, &plan)...)
}

func (r *authenticationChallengePolicyResource) Delete(ctx context.Context, req resource.DeleteRequest, resp *resource.DeleteResponse) {
	var state authenticationChallengePolicyModel
	resp.Diagnostics.Append(req.State.Get(ctx, &state)...)
	if resp.Diagnostics.HasError() {
		return
	}
	if err := r.client.Delete(ctx, "authenticationChallengePolicies", state.ID.ValueString()); err != nil && !client.IsNotFound(err) {
		resp.Diagnostics.Append(operationError("delete", "authentication challenge policy", err)...)
	}
}

func (r *authenticationChallengePolicyResource) ImportState(ctx context.Context, req resource.ImportStateRequest, resp *resource.ImportStateResponse) {
	resource.ImportStatePassthroughID(ctx, path.Root("id"), req, resp)
}

func (m authenticationChallengePolicyModel) toAPI(diagnostics *diag.Diagnostics) authenticationChallengePolicyAPIModel {
	return authenticationChallengePolicyAPIModel{
		Name: m.Name.ValueString(), Description: m.Description.ValueString(),
		ChallengeResponseChain:   policyJSONValue(m.ChallengeResponseChain.ValueString(), "challenge_response_chain", diagnostics),
		DefaultChallengeResponse: policyJSONValue(m.DefaultChallengeResponse.ValueString(), "default_challenge_response", diagnostics),
	}
}

func (m *authenticationChallengePolicyModel) fromAPI(api authenticationChallengePolicyAPIModel, diagnostics *diag.Diagnostics) {
	m.ID = types.StringValue(apiID(api.ID))
	m.Name = types.StringValue(api.Name)
	m.Description = types.StringValue(api.Description)
	m.System = types.BoolValue(api.System)
	if len(api.ChallengeResponseChain) > 0 && string(api.ChallengeResponseChain) != "null" {
		m.ChallengeResponseChain = types.StringValue(string(api.ChallengeResponseChain))
	}
	if len(api.DefaultChallengeResponse) > 0 && string(api.DefaultChallengeResponse) != "null" {
		m.DefaultChallengeResponse = types.StringValue(string(api.DefaultChallengeResponse))
	}
}

func policyJSONValue(value, field string, diagnostics *diag.Diagnostics) json.RawMessage {
	if value == "" {
		diagnostics.AddError("Invalid authentication challenge policy "+field, field+" must contain JSON")
		return nil
	}
	var decoded any
	if err := json.Unmarshal([]byte(value), &decoded); err != nil {
		diagnostics.AddError("Invalid authentication challenge policy "+field, field+" must contain valid JSON: "+err.Error())
		return nil
	}
	if field == "challenge_response_chain" {
		if _, ok := decoded.([]any); !ok {
			diagnostics.AddError("Invalid authentication challenge policy "+field, field+" must contain a JSON array")
			return nil
		}
	} else if _, ok := decoded.(map[string]any); !ok {
		diagnostics.AddError("Invalid authentication challenge policy "+field, field+" must contain a JSON object")
		return nil
	}
	var raw json.RawMessage
	if err := json.Unmarshal([]byte(value), &raw); err != nil {
		return nil
	}
	return raw
}

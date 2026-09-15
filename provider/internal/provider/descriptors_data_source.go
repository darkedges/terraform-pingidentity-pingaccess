package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ datasource.DataSource              = (*descriptorsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*descriptorsDataSource)(nil)
	_ datasource.DataSource              = (*descriptorDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*descriptorDataSource)(nil)
)

type descriptorsDataSource struct{ client *client.Client }
type descriptorsDataSourceModel struct {
	ID        types.String `tfsdk:"id"`
	Endpoint  types.String `tfsdk:"endpoint"`
	Items     types.String `tfsdk:"items"`
	ItemCount types.Int64  `tfsdk:"item_count"`
}

type descriptorDataSource struct{ client *client.Client }
type descriptorDataSourceModel struct {
	ID             types.String `tfsdk:"id"`
	Endpoint       types.String `tfsdk:"endpoint"`
	DescriptorType types.String `tfsdk:"descriptor_type"`
	Data           types.String `tfsdk:"data"`
}

var descriptorTypeEndpoints = map[string]struct{}{
	"authenticationChallengePolicies/requestMatchers/descriptors":    {},
	"authenticationChallengePolicies/responseFilters/descriptors":    {},
	"authenticationChallengePolicies/responseGenerators/descriptors": {},
	"highAvailability/availabilityProfiles/descriptors":              {},
	"highAvailability/loadBalancingStrategies/descriptors":           {},
	"identityMappings/descriptors":                                   {},
	"notificationPublishers/descriptors":                             {},
	"oidc/provider/descriptors":                                      {},
	"rejectionHandlers/descriptors":                                  {},
	"riskPolicies/descriptors":                                       {},
	"rules/descriptors":                                              {},
	"siteAuthenticators/descriptors":                                 {},
}

func NewDescriptorsDataSource() datasource.DataSource { return &descriptorsDataSource{} }
func NewDescriptorDataSource() datasource.DataSource  { return &descriptorDataSource{} }

func (d *descriptorsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_descriptors"
}
func (d *descriptorsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess plugin descriptor catalog.", Attributes: map[string]schema.Attribute{
		"id":         schema.StringAttribute{Computed: true},
		"endpoint":   schema.StringAttribute{Required: true, MarkdownDescription: "Descriptor endpoint, for example `/rules/descriptors`."},
		"items":      schema.StringAttribute{Computed: true, MarkdownDescription: "Descriptor catalog items encoded as a JSON array."},
		"item_count": schema.Int64Attribute{Computed: true},
	}}
}
func (d *descriptorsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *descriptorDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_descriptor"
}

func (d *descriptorDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess plugin descriptor selected by plugin type.", Attributes: map[string]schema.Attribute{
		"id":              schema.StringAttribute{Computed: true},
		"endpoint":        schema.StringAttribute{Required: true, MarkdownDescription: "Descriptor collection endpoint, for example `/rules/descriptors`."},
		"descriptor_type": schema.StringAttribute{Required: true, MarkdownDescription: "The plugin class/type name to retrieve."},
		"data":            schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Raw JSON descriptor returned by PingAccess."},
	}}
}

func (d *descriptorDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}

func (d *descriptorDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config descriptorDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := strings.Trim(strings.TrimSpace(config.Endpoint.ValueString()), "/")
	descriptorType := strings.TrimSpace(config.DescriptorType.ValueString())
	result, err := d.fetch(ctx, endpoint, descriptorType)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read PingAccess descriptor", err.Error())
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode PingAccess descriptor", err.Error())
		return
	}
	state := descriptorDataSourceModel{
		ID:             types.StringValue(endpoint + "/" + descriptorType),
		Endpoint:       types.StringValue("/" + endpoint),
		DescriptorType: types.StringValue(descriptorType),
		Data:           types.StringValue(string(encoded)),
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

func (d *descriptorDataSource) fetch(ctx context.Context, endpoint, descriptorType string) (any, error) {
	if endpoint == "" || descriptorType == "" {
		return nil, fmt.Errorf("endpoint and descriptor_type must not be empty")
	}
	if _, ok := descriptorTypeEndpoints[endpoint]; !ok {
		return nil, fmt.Errorf("unsupported descriptor endpoint %q", endpoint)
	}
	var result any
	if err := d.client.Do(ctx, "GET", endpoint+"/"+url.PathEscape(descriptorType), nil, &result); err != nil {
		return nil, err
	}
	return result, nil
}
func (d *descriptorsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config descriptorsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := strings.TrimSpace(config.Endpoint.ValueString())
	if endpoint == "" {
		resp.Diagnostics.AddError("Invalid descriptor endpoint", "endpoint must not be empty")
		return
	}
	if !strings.HasSuffix(strings.TrimRight(endpoint, "/"), "/descriptors") {
		resp.Diagnostics.AddError("Invalid descriptor endpoint", "endpoint must target a PingAccess descriptor catalog ending in `/descriptors`")
		return
	}
	var result map[string]any
	if err := d.client.Do(ctx, "GET", endpoint, nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read PingAccess descriptors", err.Error())
		return
	}
	rawItems, ok := result["items"]
	if !ok {
		resp.Diagnostics.AddError("Invalid descriptor response", fmt.Sprintf("%s did not return an items array", endpoint))
		return
	}
	items, ok := rawItems.([]any)
	if !ok {
		resp.Diagnostics.AddError("Invalid descriptor response", fmt.Sprintf("%s returned items with type %T", endpoint, rawItems))
		return
	}
	encoded, err := json.Marshal(items)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode descriptor catalog", err.Error())
		return
	}
	state := descriptorsDataSourceModel{ID: types.StringValue(endpoint), Endpoint: types.StringValue(endpoint), Items: types.StringValue(string(encoded)), ItemCount: types.Int64Value(int64(len(items)))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

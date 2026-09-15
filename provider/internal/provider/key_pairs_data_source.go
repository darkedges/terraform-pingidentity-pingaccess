package provider

import (
	"context"
	"encoding/json"
	"net/url"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ datasource.DataSource              = (*keyPairsDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*keyPairsDataSource)(nil)
)

type keyPairsDataSource struct{ client *client.Client }
type keyPairsDataSourceModel struct {
	ID        types.String `tfsdk:"id"`
	Filter    types.String `tfsdk:"filter"`
	Items     types.String `tfsdk:"items"`
	ItemCount types.Int64  `tfsdk:"item_count"`
}

func NewKeyPairsDataSource() datasource.DataSource { return &keyPairsDataSource{} }
func (d *keyPairsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_key_pairs"
}
func (d *keyPairsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess key-pair inventory.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "filter": schema.StringAttribute{Optional: true}, "items": schema.StringAttribute{Computed: true, MarkdownDescription: "Key-pair records encoded as a JSON array."}, "item_count": schema.Int64Attribute{Computed: true}}}
}
func (d *keyPairsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *keyPairsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config keyPairsDataSourceModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	endpoint := "keyPairs"
	if filter := strings.TrimSpace(config.Filter.ValueString()); filter != "" {
		endpoint += "?" + url.Values{"filter": []string{filter}}.Encode()
	}
	var result struct {
		Items []any `json:"items"`
	}
	if err := d.client.Do(ctx, "GET", endpoint, nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read PingAccess key pairs", err.Error())
		return
	}
	encoded, err := json.Marshal(result.Items)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode key pairs", err.Error())
		return
	}
	state := keyPairsDataSourceModel{ID: types.StringValue(endpoint), Filter: config.Filter, Items: types.StringValue(string(encoded)), ItemCount: types.Int64Value(int64(len(result.Items)))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var _ datasource.DataSource = (*staticOAuthOIDCJWKSDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*staticOAuthOIDCJWKSDataSource)(nil)

type staticOAuthOIDCJWKSDataSource struct{ client *client.Client }
type staticOAuthOIDCJWKSModel struct {
	ID       types.String `tfsdk:"id"`
	Keys     types.String `tfsdk:"keys"`
	KeyCount types.Int64  `tfsdk:"key_count"`
}

func NewStaticOAuthOIDCJWKSDataSource() datasource.DataSource {
	return &staticOAuthOIDCJWKSDataSource{}
}
func (d *staticOAuthOIDCJWKSDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_static_oauth_oidc_jwks"
}
func (d *staticOAuthOIDCJWKSDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Public static OAuth/OIDC keys (JWKS).", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "keys": schema.StringAttribute{Computed: true}, "key_count": schema.Int64Attribute{Computed: true}}}
}
func (d *staticOAuthOIDCJWKSDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *staticOAuthOIDCJWKSDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var result struct {
		Keys []any `json:"keys"`
	}
	if err := d.client.Do(ctx, "GET", "keyPairs/oauthOpenIdConnect/JWKS", nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read static OAuth/OIDC JWKS", err.Error())
		return
	}
	encoded, err := json.Marshal(result.Keys)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode static OAuth/OIDC JWKS", err.Error())
		return
	}
	state := staticOAuthOIDCJWKSModel{ID: types.StringValue("static_oauth_oidc_jwks"), Keys: types.StringValue(string(encoded)), KeyCount: types.Int64Value(int64(len(result.Keys)))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

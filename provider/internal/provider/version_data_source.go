package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var (
	_ datasource.DataSource              = (*versionDataSource)(nil)
	_ datasource.DataSourceWithConfigure = (*versionDataSource)(nil)
)

type versionDataSource struct{ client *client.Client }
type versionDataSourceModel struct {
	Version types.String `tfsdk:"version"`
}

func NewVersionDataSource() datasource.DataSource { return &versionDataSource{} }
func (d *versionDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_version"
}
func (d *versionDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "The PingAccess server version.", Attributes: map[string]schema.Attribute{"version": schema.StringAttribute{Computed: true}}}
}
func (d *versionDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *versionDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	version, err := d.client.Version(ctx)
	if err != nil {
		resp.Diagnostics.AddError("Unable to read PingAccess version", err.Error())
		return
	}
	resp.Diagnostics.Append(resp.State.Set(ctx, &versionDataSourceModel{Version: types.StringValue(version.Version)})...)
}

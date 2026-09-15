package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var _ datasource.DataSource = (*configExportDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*configExportDataSource)(nil)

type configExportDataSource struct{ client *client.Client }
type configExportModel struct {
	ID   types.String `tfsdk:"id"`
	Data types.String `tfsdk:"data"`
}

func NewConfigExportDataSource() datasource.DataSource { return &configExportDataSource{} }
func (d *configExportDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_export"
}
func (d *configExportDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "A PingAccess JSON configuration export.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "data": schema.StringAttribute{Computed: true, Sensitive: true, MarkdownDescription: "Complete ExportData payload encoded as JSON."}}}
}
func (d *configExportDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *configExportDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var result map[string]any
	if err := d.client.Do(ctx, "GET", "config/export", nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to export PingAccess configuration", err.Error())
		return
	}
	encoded, err := json.Marshal(result)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode PingAccess export", err.Error())
		return
	}
	state := configExportModel{ID: types.StringValue("config_export"), Data: types.StringValue(string(encoded))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

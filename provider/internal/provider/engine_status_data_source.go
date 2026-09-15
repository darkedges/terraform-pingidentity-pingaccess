package provider

import (
	"context"
	"encoding/json"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var _ datasource.DataSource = (*engineStatusDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*engineStatusDataSource)(nil)

type engineStatusDataSource struct{ client *client.Client }
type engineStatusModel struct {
	ID                types.String `tfsdk:"id"`
	CurrentServerTime types.Int64  `tfsdk:"current_server_time"`
	EnginesStatus     types.String `tfsdk:"engines_status"`
	EngineCount       types.Int64  `tfsdk:"engine_count"`
}

func NewEngineStatusDataSource() datasource.DataSource { return &engineStatusDataSource{} }
func (d *engineStatusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_engine_status"
}
func (d *engineStatusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess engine clustering health.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "current_server_time": schema.Int64Attribute{Computed: true}, "engines_status": schema.StringAttribute{Computed: true}, "engine_count": schema.Int64Attribute{Computed: true}}}
}
func (d *engineStatusDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *engineStatusDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var result struct {
		CurrentServerTime int64          `json:"currentServerTime"`
		EnginesStatus     map[string]any `json:"enginesStatus"`
	}
	if err := d.client.Do(ctx, "GET", "engines/status", nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read engine status", err.Error())
		return
	}
	encoded, err := json.Marshal(result.EnginesStatus)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode engine status", err.Error())
		return
	}
	state := engineStatusModel{ID: types.StringValue("engine_status"), CurrentServerTime: types.Int64Value(result.CurrentServerTime), EnginesStatus: types.StringValue(string(encoded)), EngineCount: types.Int64Value(int64(len(result.EnginesStatus)))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

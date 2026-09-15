package provider

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var _ datasource.DataSource = (*configWorkflowsDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*configWorkflowsDataSource)(nil)

type configWorkflowsDataSource struct{ client *client.Client }
type configWorkflowsModel struct {
	ID        types.String `tfsdk:"id"`
	Kind      types.String `tfsdk:"kind"`
	Items     types.String `tfsdk:"items"`
	ItemCount types.Int64  `tfsdk:"item_count"`
}

func NewConfigWorkflowsDataSource() datasource.DataSource { return &configWorkflowsDataSource{} }
func (d *configWorkflowsDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_config_workflows"
}
func (d *configWorkflowsDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "Pending PingAccess configuration export/import workflows.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "kind": schema.StringAttribute{Required: true, MarkdownDescription: "`export` or `import`."}, "items": schema.StringAttribute{Computed: true}, "item_count": schema.Int64Attribute{Computed: true}}}
}
func (d *configWorkflowsDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *configWorkflowsDataSource) Read(ctx context.Context, req datasource.ReadRequest, resp *datasource.ReadResponse) {
	var config configWorkflowsModel
	resp.Diagnostics.Append(req.Config.Get(ctx, &config)...)
	if resp.Diagnostics.HasError() {
		return
	}
	kind := strings.ToLower(strings.TrimSpace(config.Kind.ValueString()))
	endpoint := ""
	switch kind {
	case "export":
		endpoint = "config/export/workflows"
	case "import":
		endpoint = "config/import/workflows"
	default:
		resp.Diagnostics.AddError("Invalid workflow kind", fmt.Sprintf("kind must be export or import, got %q", kind))
		return
	}
	var result struct {
		Items []any `json:"items"`
	}
	if err := d.client.Do(ctx, "GET", endpoint, nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read configuration workflows", err.Error())
		return
	}
	encoded, err := json.Marshal(result.Items)
	if err != nil {
		resp.Diagnostics.AddError("Unable to encode configuration workflows", err.Error())
		return
	}
	state := configWorkflowsModel{ID: types.StringValue(kind + "_config_workflows"), Kind: types.StringValue(kind), Items: types.StringValue(string(encoded)), ItemCount: types.Int64Value(int64(len(result.Items)))}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

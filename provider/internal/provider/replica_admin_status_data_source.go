package provider

import (
	"context"

	"github.com/hashicorp/terraform-plugin-framework/datasource"
	"github.com/hashicorp/terraform-plugin-framework/datasource/schema"
	"github.com/hashicorp/terraform-plugin-framework/types"
	"pingaccess-emulator/provider/internal/client"
)

var _ datasource.DataSource = (*replicaAdminStatusDataSource)(nil)
var _ datasource.DataSourceWithConfigure = (*replicaAdminStatusDataSource)(nil)

type replicaAdminStatusDataSource struct{ client *client.Client }
type replicaAdminStatusModel struct {
	ID                        types.String `tfsdk:"id"`
	Identifier                types.String `tfsdk:"identifier"`
	ConfigurationLastModified types.String `tfsdk:"configuration_last_modified"`
}

func NewReplicaAdminStatusDataSource() datasource.DataSource { return &replicaAdminStatusDataSource{} }
func (d *replicaAdminStatusDataSource) Metadata(_ context.Context, req datasource.MetadataRequest, resp *datasource.MetadataResponse) {
	resp.TypeName = req.ProviderTypeName + "_replica_admin_status"
}
func (d *replicaAdminStatusDataSource) Schema(_ context.Context, _ datasource.SchemaRequest, resp *datasource.SchemaResponse) {
	resp.Schema = schema.Schema{MarkdownDescription: "PingAccess replica administrator replication status.", Attributes: map[string]schema.Attribute{"id": schema.StringAttribute{Computed: true}, "identifier": schema.StringAttribute{Computed: true}, "configuration_last_modified": schema.StringAttribute{Computed: true}}}
}
func (d *replicaAdminStatusDataSource) Configure(_ context.Context, req datasource.ConfigureRequest, resp *datasource.ConfigureResponse) {
	d.client = configuredClient(req.ProviderData, &resp.Diagnostics)
}
func (d *replicaAdminStatusDataSource) Read(ctx context.Context, _ datasource.ReadRequest, resp *datasource.ReadResponse) {
	var result struct {
		Identifier                string `json:"identifier"`
		ConfigurationLastModified string `json:"configurationLastModified"`
	}
	if err := d.client.Do(ctx, "GET", "adminConfig/replicaAdmin/status", nil, &result); err != nil {
		resp.Diagnostics.AddError("Unable to read replica admin status", err.Error())
		return
	}
	state := replicaAdminStatusModel{ID: types.StringValue("replica_admin_status"), Identifier: types.StringValue(result.Identifier), ConfigurationLastModified: types.StringValue(result.ConfigurationLastModified)}
	resp.Diagnostics.Append(resp.State.Set(ctx, &state)...)
}

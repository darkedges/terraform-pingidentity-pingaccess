package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestUnknownResourcesSettingsModelRoundTrip(t *testing.T) {
	model := unknownResourcesSettingsModel{ErrorStatusCode: types.Int64Value(410), ErrorTemplateFile: types.StringValue("unknown.vm"), ErrorContentType: types.StringValue("HTML"), AgentDefaultMode: types.StringValue("PASSTHROUGH"), AgentDefaultCacheTTL: types.Int64Value(60), AuditLevel: types.StringValue("ON")}
	api := model.toAPI()
	var restored unknownResourcesSettingsModel
	restored.fromAPI(api)
	if restored.ID.ValueString() != "unknown_resources_settings" || restored.ErrorStatusCode.ValueInt64() != 410 || restored.AgentDefaultMode.ValueString() != "PASSTHROUGH" {
		t.Fatalf("unexpected restored settings: %#v", restored)
	}
}

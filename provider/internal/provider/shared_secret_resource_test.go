package provider

import (
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestSharedSecretFromAPIAcceptsNumericCreated(t *testing.T) {
	var api sharedSecretAPIModel
	if err := json.Unmarshal([]byte(`{"id":12,"created":1700000000000,"secret":{"value":"secret"}}`), &api); err != nil {
		t.Fatal(err)
	}

	state := sharedSecretModel{}
	state.fromAPI(api)
	if state.ID.ValueString() != "12" || state.Created.ValueString() != "1700000000000" {
		t.Fatalf("unexpected state: id=%q created=%q", state.ID.ValueString(), state.Created.ValueString())
	}
}

func TestSharedSecretFromAPILeavesMissingCreatedEmpty(t *testing.T) {
	state := sharedSecretModel{Created: types.StringValue("old")}
	state.fromAPI(sharedSecretAPIModel{ID: json.RawMessage(`"12"`)})
	if state.Created.ValueString() != "" {
		t.Fatalf("expected missing created value to be empty, got %q", state.Created.ValueString())
	}
}

package provider

import (
	"context"
	"encoding/json"
	"strings"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestWebSessionToAPIIncludesExplicitEmptyScopes(t *testing.T) {
	empty, diags := types.SetValueFrom(context.Background(), types.StringType, []string{})
	if diags.HasError() {
		t.Fatalf("could not construct empty scope set: %v", diags)
	}
	model := webSessionModel{Scopes: empty}
	var diagnostics diag.Diagnostics
	encoded, err := json.Marshal(model.toAPI(context.Background(), &diagnostics))
	if err != nil {
		t.Fatalf("could not encode web session request: %v", err)
	}
	if diagnostics.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diagnostics)
	}
	if string(encoded) == "" || !strings.Contains(string(encoded), `"scopes":[]`) {
		t.Fatalf("request must include an explicit empty scopes array: %s", encoded)
	}
}

func TestWebSessionFromAPIReadsRemoteScopeDrift(t *testing.T) {
	ctx := context.Background()
	empty, diags := types.SetValueFrom(ctx, types.StringType, []string{})
	if diags.HasError() {
		t.Fatalf("could not construct empty scope set: %v", diags)
	}
	model := webSessionModel{Scopes: empty}
	model.fromAPI(ctx, webSessionAPIModel{Scopes: []string{"address", "email", "phone", "profile"}}, &diags)
	if diags.HasError() {
		t.Fatalf("unexpected diagnostics: %v", diags)
	}
	expected, _ := types.SetValueFrom(ctx, types.StringType, []string{"address", "email", "phone", "profile"})
	if !model.Scopes.Equal(expected) {
		t.Fatalf("remote scope drift was hidden: %#v", model.Scopes)
	}
}

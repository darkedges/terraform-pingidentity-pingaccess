package provider

import (
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestKeyPairFromAPIPreservesNullCommonName(t *testing.T) {
	model := keyPairModel{CommonName: types.StringNull()}
	model.fromAPI(keyPairAPIModel{ID: []byte(`12`), Alias: "browser"})
	if !model.CommonName.IsNull() {
		t.Fatalf("empty API common name should remain null: %#v", model.CommonName)
	}
}

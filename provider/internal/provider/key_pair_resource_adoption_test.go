package provider

import (
	"testing"

	"pingaccess-emulator/provider/internal/client"
)

func TestIsKeyPairAliasConflict(t *testing.T) {
	err := &client.APIError{StatusCode: 422, Body: `{"flash":["Key Pair already exists with alias 'browser'"]}`}
	if !isKeyPairAliasConflict(err) {
		t.Fatal("expected key-pair alias conflict to be recognized")
	}
}

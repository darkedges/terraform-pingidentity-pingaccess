package provider

import (
	"testing"

	"pingaccess-emulator/provider/internal/client"
)

func TestIsCertificateInUse(t *testing.T) {
	err := &client.APIError{StatusCode: 422, Body: `{"flash":["Trusted Certificate cannot be deleted. The Trusted Certificate is used by the Trusted Certificate Group(s) 'demo'."]}`}
	if !isCertificateInUse(err) {
		t.Fatal("expected in-use certificate response to be recognized")
	}
}

package provider

import (
	"encoding/json"
	"testing"
)

func TestKeyPairAPIModelAcceptsObjectChainCertificates(t *testing.T) {
	var model keyPairAPIModel
	err := json.Unmarshal([]byte(`{"id":12,"alias":"browser","chainCertificates":[{"id":1,"alias":"root"}]}`), &model)
	if err != nil {
		t.Fatalf("key pair response should accept certificate objects: %v", err)
	}
	if len(model.ChainCertificates) != 0 {
		t.Fatalf("metadata objects should not become string chain certificates: %#v", model.ChainCertificates)
	}
}

func TestKeyPairAPIModelAcceptsStringChainCertificates(t *testing.T) {
	var model keyPairAPIModel
	err := json.Unmarshal([]byte(`{"chainCertificates":["root.pem"]}`), &model)
	if err != nil {
		t.Fatalf("key pair response should accept string certificates: %v", err)
	}
	if len(model.ChainCertificates) != 1 || model.ChainCertificates[0] != "root.pem" {
		t.Fatalf("string chain certificate was not retained: %#v", model.ChainCertificates)
	}
}

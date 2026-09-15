package provider

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/diag"
	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestFindRootApplicationResource(t *testing.T) {
	items := []applicationNestedAPIModel{
		{Name: "API v1", ID: json.RawMessage(`11`)},
		{Name: "Root Resource", ID: json.RawMessage(`12`)},
	}

	root, found := findRootApplicationResource(items)
	if !found {
		t.Fatal("expected to find the automatically-created Root Resource")
	}
	if apiID(root.ID) != "12" {
		t.Fatalf("found resource ID %q, want 12", apiID(root.ID))
	}

	if _, found := findRootApplicationResource(items[:1]); found {
		t.Fatal("unexpectedly found a root resource in a list without one")
	}
}

func TestNestedResourceOmitsUnsetAuthenticationChallengePolicy(t *testing.T) {
	payload, err := json.Marshal(applicationNestedAPIModel{
		AuthenticationChallengePolicyID: optionalApplicationID("0"),
	})
	if err != nil {
		t.Fatal(err)
	}

	var body map[string]json.RawMessage
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	if _, exists := body["authenticationChallengePolicyId"]; exists {
		t.Fatalf("unset authentication challenge policy should be omitted, got %s", payload)
	}

	const policyID = "8d162b26-4bf1-4d1d-9b46-f16a5d9bf747"
	payload, err = json.Marshal(applicationNestedAPIModel{
		AuthenticationChallengePolicyID: optionalApplicationID(policyID),
	})
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(payload, &body); err != nil {
		t.Fatal(err)
	}
	var got string
	if err := json.Unmarshal(body["authenticationChallengePolicyId"], &got); err != nil {
		t.Fatal(err)
	}
	if got != policyID {
		t.Fatalf("authentication challenge policy ID = %q, want %q", got, policyID)
	}
}

func TestRootResourceMethodsMustMatchExistingMethods(t *testing.T) {
	ctx := context.Background()
	configured, diags := types.SetValueFrom(ctx, types.StringType, []string{"HEAD", "GET"})
	if diags.HasError() {
		t.Fatal(diags.Errors())
	}
	var diagnostics diag.Diagnostics
	if !rootResourceMethodsMatchPlan(ctx, configured, []string{"GET", "HEAD"}, &diagnostics) {
		t.Fatalf("matching root methods rejected: %v", diagnostics.Errors())
	}
	if diagnostics.HasError() {
		t.Fatalf("matching root methods produced diagnostics: %v", diagnostics.Errors())
	}

	diagnostics = nil
	if rootResourceMethodsMatchPlan(ctx, configured, []string{"GET", "POST"}, &diagnostics) {
		t.Fatal("expected a changed root method set to be rejected")
	}
	if !diagnostics.HasError() {
		t.Fatal("expected diagnostic explaining that root methods cannot be changed")
	}
}

func TestPreserveRootResourceAPIFieldsForUpdate(t *testing.T) {
	current := applicationNestedAPIModel{
		Methods:      []string{"GET", "HEAD"},
		PathPatterns: []pathPatternAPIModel{{Pattern: "/", Type: "WILDCARD"}},
		PathPrefixes: []string{"/"},
	}
	body := applicationNestedAPIModel{
		Methods: []string{"GET"},
	}

	preserveRootResourceAPIFields(&body, current)
	if !equalStringSets(body.Methods, current.Methods) {
		t.Fatalf("methods = %#v, want preserved methods %#v", body.Methods, current.Methods)
	}
	if !equalPathPatternSets(body.PathPatterns, current.PathPatterns) {
		t.Fatalf("path patterns = %#v, want preserved path patterns %#v", body.PathPatterns, current.PathPatterns)
	}
	if !equalStringSets(body.PathPrefixes, current.PathPrefixes) {
		t.Fatalf("path prefixes = %#v, want preserved path prefixes %#v", body.PathPrefixes, current.PathPrefixes)
	}

	payload, err := json.Marshal(body)
	if err != nil {
		t.Fatal(err)
	}
	var encoded map[string]json.RawMessage
	if err := json.Unmarshal(payload, &encoded); err != nil {
		t.Fatal(err)
	}
	var encodedPatterns []pathPatternAPIModel
	if err := json.Unmarshal(encoded["pathPatterns"], &encodedPatterns); err != nil {
		t.Fatalf("decode preserved pathPatterns from %s: %v", payload, err)
	}
	if !equalPathPatternSets(encodedPatterns, current.PathPatterns) {
		t.Fatalf("encoded path patterns = %#v, want %#v", encodedPatterns, current.PathPatterns)
	}
}

func TestStandardResourceRequiresMethodsButRootResourceDoesNot(t *testing.T) {
	ctx := context.Background()
	var diagnostics diag.Diagnostics
	if validateStandardResourceMethods(ctx, applicationNestedModel{}, &diagnostics) {
		t.Fatal("expected standard resource without methods to be rejected")
	}
	if !diagnostics.HasError() {
		t.Fatal("expected missing-methods diagnostic")
	}

	diagnostics = nil
	if !validateStandardResourceMethods(ctx, applicationNestedModel{RootResource: types.BoolValue(true)}, &diagnostics) {
		t.Fatalf("root resource without configured methods rejected: %v", diagnostics.Errors())
	}
	if diagnostics.HasError() {
		t.Fatalf("root resource produced diagnostics: %v", diagnostics.Errors())
	}
}

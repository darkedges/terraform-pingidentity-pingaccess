package provider

import (
	"context"
	"testing"

	"github.com/hashicorp/terraform-plugin-framework/types"
)

func TestPingFederateAccessTokensReadPreservesMaskedClientSecret(t *testing.T) {
	ctx := context.Background()
	configuredSecret := "local-test-secret"
	credentials := oauthClientCredentialsModel{
		ClientID: types.StringValue("pa-rs"),
		ClientSecret: mustHiddenFieldList(t, ctx, hiddenFieldModel{
			Value:          types.StringValue(configuredSecret),
			EncryptedValue: types.StringNull(),
		}),
		KeyPairID:        types.Int64Value(0),
		CredentialsType:  types.StringValue("SECRET"),
		SigningAlgorithm: types.StringNull(),
	}
	credentialList, diags := types.ListValueFrom(ctx, oauthCredentialsObjectType(), []oauthClientCredentialsModel{credentials})
	if diags.HasError() {
		t.Fatalf("failed to build configured credentials: %v", diags)
	}
	state := pingFederateAccessTokensModel{ClientCredentials: credentialList}
	state.fromAPI(ctx, pingFederateAccessTokensAPIModel{
		SubjectAttributeName: "UserName",
		ClientCredentials: &oauthClientCredentialsAPIModel{
			ClientID: "pa-rs",
			ClientSecret: &hiddenFieldAPIModel{
				Value:          "",
				EncryptedValue: "encrypted-secret",
			},
		},
	}, &diags)
	if diags.HasError() {
		t.Fatalf("read produced diagnostics: %v", diags)
	}

	var result []oauthClientCredentialsModel
	if got := state.ClientCredentials.ElementsAs(ctx, &result, false); got.HasError() {
		t.Fatalf("failed to decode state credentials: %v", got)
	}
	if len(result) != 1 {
		t.Fatalf("got %d credentials; want 1", len(result))
	}
	var secrets []hiddenFieldModel
	if got := result[0].ClientSecret.ElementsAs(ctx, &secrets, false); got.HasError() {
		t.Fatalf("failed to decode state secret: %v", got)
	}
	if len(secrets) != 1 || secrets[0].Value.ValueString() != configuredSecret {
		t.Fatalf("read did not preserve the configured secret")
	}
	if secrets[0].EncryptedValue.ValueString() != "encrypted-secret" {
		t.Fatalf("read did not retain the API's encrypted secret representation")
	}
	if !result[0].SigningAlgorithm.IsNull() {
		t.Fatalf("read changed an omitted signing algorithm from null to %q", result[0].SigningAlgorithm.ValueString())
	}
}

func TestPingFederateAccessTokensReadPreservesConfiguredSigningAlgorithm(t *testing.T) {
	ctx := context.Background()
	credentials := oauthClientCredentialsModel{
		ClientID:         types.StringValue("pa-rs"),
		ClientSecret:     types.ListNull(hiddenFieldObjectType()),
		KeyPairID:        types.Int64Value(0),
		CredentialsType:  types.StringValue("SECRET"),
		SigningAlgorithm: types.StringValue("RS256"),
	}
	credentialList, diags := types.ListValueFrom(ctx, oauthCredentialsObjectType(), []oauthClientCredentialsModel{credentials})
	if diags.HasError() {
		t.Fatalf("failed to build configured credentials: %v", diags)
	}
	state := pingFederateAccessTokensModel{ClientCredentials: credentialList}
	state.fromAPI(ctx, pingFederateAccessTokensAPIModel{
		ClientCredentials: &oauthClientCredentialsAPIModel{ClientID: "pa-rs", CredentialsType: "SECRET"},
	}, &diags)
	if diags.HasError() {
		t.Fatalf("read produced diagnostics: %v", diags)
	}

	var result []oauthClientCredentialsModel
	if got := state.ClientCredentials.ElementsAs(ctx, &result, false); got.HasError() {
		t.Fatalf("failed to decode state credentials: %v", got)
	}
	if len(result) != 1 || result[0].SigningAlgorithm.ValueString() != "RS256" {
		t.Fatalf("read did not preserve the configured signing algorithm")
	}
}

func mustHiddenFieldList(t *testing.T, ctx context.Context, value hiddenFieldModel) types.List {
	t.Helper()
	result, diags := types.ListValueFrom(ctx, hiddenFieldObjectType(), []hiddenFieldModel{value})
	if diags.HasError() {
		t.Fatalf("failed to build hidden field list: %v", diags)
	}
	return result
}

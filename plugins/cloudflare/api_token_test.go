package cloudflare

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

const (
	exampleAPIToken  = "cfut_AbCdEfGhIjKlMnOpQrStUvWxYz0123456789-_EXAMPLE"
	exampleAccountID = "0123456789abcdef0123456789abcdef"
)

func TestAPITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"token only": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token: exampleAPIToken,
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"CLOUDFLARE_API_TOKEN": exampleAPIToken,
				},
			},
		},
		"token and account id": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token:     exampleAPIToken,
				fieldname.AccountID: exampleAccountID,
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"CLOUDFLARE_API_TOKEN":  exampleAPIToken,
					"CLOUDFLARE_ACCOUNT_ID": exampleAccountID,
				},
			},
		},
	})
}

func TestAPITokenImporter(t *testing.T) {
	plugintest.TestImporter(t, APIToken().Importer, map[string]plugintest.ImportCase{
		"token only": {
			Environment: map[string]string{
				"CLOUDFLARE_API_TOKEN": exampleAPIToken,
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: exampleAPIToken,
					},
				},
			},
		},
		"token and account id": {
			Environment: map[string]string{
				"CLOUDFLARE_API_TOKEN":  exampleAPIToken,
				"CLOUDFLARE_ACCOUNT_ID": exampleAccountID,
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:     exampleAPIToken,
						fieldname.AccountID: exampleAccountID,
					},
				},
			},
		},
	})
}

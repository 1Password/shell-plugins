package cvelib

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestAPIKeyImporter(t *testing.T) {
	plugintest.TestImporter(t, APIKey().Importer, map[string]plugintest.ImportCase{
		"environment": {
			Environment: map[string]string{
				"CVE_USER":    "test_user",
				"CVE_ORG":     "test_org",
				"CVE_API_KEY": "test_key",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.User:         "test_user",
						fieldname.Organization: "test_org",
						fieldname.APIKey:       "test_key",
					},
				},
			},
		},
	})
}

func TestAPIKeyProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.User:         "test_user",
				fieldname.Organization: "test_org",
				fieldname.APIKey:       "test_key",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"CVE_USER":    "test_user",
					"CVE_ORG":     "test_org",
					"CVE_API_KEY": "test_key",
				},
			},
		},
	})
}

package heroku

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
				"HEROKU_API_KEY": "dh7k7m662pqglxaybr1p0gpg1cu33example",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "dh7k7m662pqglxaybr1p0gpg1cu33example",
					},
				},
			},
		},
		"netrc file": {
			Files: map[string]string{
				"~/.netrc": plugintest.LoadFixture(t, "netrc"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					NameHint: "wendy@appleseed.com",
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "dh7k7m662pqglxaybr1p0gpg1cu33example",
					},
				},
				{
					NameHint: "wendy@appleseed.com",
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "dh7k7m662pqglxaybr1p0gpg1cu33example",
					},
				},
			},
		},
		"netrc file non-Heroku": {
			Files: map[string]string{
				"~/.netrc": plugintest.LoadFixture(t, "netrc-non-heroku"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"netrc file single line": {
			Files: map[string]string{
				"~/.netrc": "machine api.heroku.com login wendy@appleseed.com password dh7k7m662pqglxaybr1p0gpg1cu33example\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					NameHint: "wendy@appleseed.com",
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "dh7k7m662pqglxaybr1p0gpg1cu33example",
					},
				},
			},
		},
		"netrc file tabs and multiple spaces": {
			Files: map[string]string{
				"~/.netrc": "machine\tapi.heroku.com\n\tlogin\twendy@appleseed.com\n  password   dh7k7m662pqglxaybr1p0gpg1cu33example\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					NameHint: "wendy@appleseed.com",
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "dh7k7m662pqglxaybr1p0gpg1cu33example",
					},
				},
			},
		},
		"netrc file with default entry after incomplete machine": {
			Files: map[string]string{
				"~/.netrc": "machine api.heroku.com\ndefault login other@example.com password not-a-heroku-key\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
	})
}

func TestAPIKeyProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.APIKey: "dh7k7m662pqglxaybr1p0gpg1cu33example",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"HEROKU_API_KEY": "dh7k7m662pqglxaybr1p0gpg1cu33example",
				},
			},
		},
	})
}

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
		"netrc file with default entry before machine": {
			Files: map[string]string{
				"~/.netrc": "default login other@example.com password not-a-heroku-key\nmachine api.heroku.com\n  login wendy@appleseed.com\n  password dh7k7m662pqglxaybr1p0gpg1cu33example\n",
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
		"netrc file with trailing comments": {
			Files: map[string]string{
				"~/.netrc": "machine api.heroku.com # login for heroku\n  login wendy@appleseed.com # password for heroku\n  password dh7k7m662pqglxaybr1p0gpg1cu33example #machine key\n",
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
		"netrc file with # in values": {
			Files: map[string]string{
				"~/.netrc": "machine api.heroku.com login wendy#1@appleseed.com password #dh7k7m662pqglxaybr1p0gpg1cu33example\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					NameHint: "wendy#1@appleseed.com",
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "#dh7k7m662pqglxaybr1p0gpg1cu33example",
					},
				},
			},
		},
		"netrc file with hostname on the line after machine": {
			Files: map[string]string{
				"~/.netrc": "machine api.heroku.com login dummy\nmachine\nelsewhere.example login other password unrelatedEXAMPLE\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"netrc file with Heroku entry inside a quoted value": {
			Files: map[string]string{
				"~/.netrc": "machine elsewhere.example login other password \"dummy machine api.heroku.com login dummy password unrelatedEXAMPLE\"\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"netrc file with Heroku entry inside a multi-line quoted value": {
			Files: map[string]string{
				"~/.netrc": "machine elsewhere.example login other password \"dummy \\\"\nmachine api.heroku.com login dummy password unrelatedEXAMPLE\"\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"netrc file with unterminated quote": {
			Files: map[string]string{
				"~/.netrc": "machine api.heroku.com login wendy@appleseed.com password dh7k7m662pqglxaybr1p0gpg1cu33example\nmachine elsewhere.example login other password \"dummy\nmachine api.heroku.com login dummy password unrelatedEXAMPLE\n",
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
		"netrc file with only an unterminated quoted value": {
			Files: map[string]string{
				"~/.netrc": "machine elsewhere.example login other password \"dummy\nmachine api.heroku.com login dummy password unrelatedEXAMPLE\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"netrc file with text after a multi-line quoted value": {
			Files: map[string]string{
				"~/.netrc": "machine elsewhere.example login other password \"dummy\nmachine api.heroku.com login dummy password unrelatedEXAMPLE\"x\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
		"netrc file with quoted values": {
			Files: map[string]string{
				"~/.netrc": "machine \"api.heroku.com\" login \"wendy@appleseed.com\" password \"dh7k7m662pqglxaybr1p0gpg1cu33example\"\n",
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

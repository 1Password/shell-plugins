package buildkite

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestAPITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Organization: "example",
				fieldname.Token:        "bkua_abcdefghijklmnopqrstuvwxyz1234567890abcd",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"BUILDKITE_ORGANIZATION_SLUG": "example",
					"BUILDKITE_API_TOKEN":         "bkua_abcdefghijklmnopqrstuvwxyz1234567890abcd",
				},
			},
		},
	})
}

func TestAPITokenImporter(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", "")
	plugintest.TestImporter(t, APIToken().Importer, map[string]plugintest.ImportCase{
		"environment": {
			Environment: map[string]string{
				"BUILDKITE_ORGANIZATION_SLUG": "example",
				"BUILDKITE_API_TOKEN":         "bkua_abcdefghijklmnopqrstuvwxyz1234567890abcd",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Organization: "example",
						fieldname.Token:        "bkua_abcdefghijklmnopqrstuvwxyz1234567890abcd",
					},
				},
			},
		},
		"mixed organizations": {
			Files: map[string]string{"~/.config/bk.yaml": `organizations:
  keychain: {}
  example-org:
    api_token: dummyEXAMPLE
  empty: {}
`},
			ExpectedCandidates: []sdk.ImportCandidate{{NameHint: "example-org", Fields: map[sdk.FieldName]string{fieldname.Organization: "example-org", fieldname.Token: "dummyEXAMPLE"}}},
		},
		"XDG config": {
			Environment:        map[string]string{"XDG_CONFIG_HOME": "/custom"},
			Files:              map[string]string{"/custom/bk.yaml": "organizations:\n  example-org:\n    api_token: dummyEXAMPLE\n"},
			ExpectedCandidates: []sdk.ImportCandidate{{NameHint: "example-org", Fields: map[sdk.FieldName]string{fieldname.Organization: "example-org", fieldname.Token: "dummyEXAMPLE"}}},
		},
		"config file default path": {
			Files: map[string]string{
				"~/.config/bk.yaml": plugintest.LoadFixture(t, "bk.yaml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Organization: "example",
						fieldname.Token:        "bkua_abcdefghijklmnopqrstuvwxyz1234567890abcd",
					},
					NameHint: "example",
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Organization: "example2",
						fieldname.Token:        "bkua_abcdefghijklmnopqrstuvwxyz1234567890defg",
					},
					NameHint: "example2",
				},
			},
		},
	})
}

func TestAPIKeyNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, BuildkiteCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"no for --help": {
			Args:              []string{"--help"},
			ExpectedNeedsAuth: false,
		},
		"no for --version": {
			Args:              []string{"--version"},
			ExpectedNeedsAuth: false,
		},
		"no for configure": {
			Args:              []string{"configure"},
			ExpectedNeedsAuth: false,
		},
		"no for without args": {
			Args:              []string{},
			ExpectedNeedsAuth: false,
		},
		"no for configure with flags":      {Args: []string{"configure", "--org", "example-org"}},
		"no for login":                     {Args: []string{"auth", "login"}},
		"no for logout":                    {Args: []string{"auth", "logout"}},
		"no for token export":              {Args: []string{"auth", "token", "--json"}},
		"no for token export with options": {Args: []string{"--org", "example-org", "auth", "--no-input", "token"}},
		"yes for auth status":              {Args: []string{"auth", "status"}, ExpectedNeedsAuth: true},
		"yes for whoami":                   {Args: []string{"whoami"}, ExpectedNeedsAuth: true},
		"yes for build list":               {Args: []string{"build", "list"}, ExpectedNeedsAuth: true},
		"yes for all other commands": {
			Args:              []string{"example"},
			ExpectedNeedsAuth: true,
		},
	})
}

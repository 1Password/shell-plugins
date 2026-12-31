package github

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestPersonalAccessTokenImporter(t *testing.T) {
	// Keep the environment the tests run in from changing where the config file is looked up.
	t.Setenv("GH_CONFIG_DIR", "")
	t.Setenv("XDG_CONFIG_HOME", "")

	plugintest.TestImporter(t, PersonalAccessToken().Importer, map[string]plugintest.ImportCase{
		"GITHUB_TOKEN": {
			Environment: map[string]string{
				"GITHUB_TOKEN": "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					},
				},
			},
		},
		"GH_TOKEN": {
			Environment: map[string]string{
				"GH_TOKEN": "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					},
				},
			},
		},
		"GITHUB_PAT": {
			Environment: map[string]string{
				"GITHUB_PAT": "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					},
				},
			},
		},
		"GitHub Enterprise": {
			Environment: map[string]string{
				"GH_ENTERPRISE_TOKEN": "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
				"GH_HOST":             "github.acme.com",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
						fieldname.Host:  "github.acme.com",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Host: "github.acme.com",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Host: "github.acme.com",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Host: "github.acme.com",
					},
				},
			},
		},
		"GitHub config file": {
			Files: map[string]string{
				"~/.config/gh/hosts.yml": plugintest.LoadFixture(t, "hosts.yml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "ghp_B2xokoZVNaqxLhWzxXY0MoARZyZlgEXAMPLE",
					},
				},
				{
					NameHint: "enterprise.github.com",
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "ghp_4v7aWhddhdqyIR1RmqiRcUjTgzrNFEXAMPLE",
						fieldname.Host:  "enterprise.github.com",
					},
				},
			},
		},
		"GitHub config file with a fine-grained token": {
			Files: map[string]string{
				"~/.config/gh/hosts.yml": plugintest.LoadFixture(t, "hosts_fine_grained_token.yml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					},
				},
			},
		},
		"GitHub config file with multiple accounts per host": {
			Files: map[string]string{
				"~/.config/gh/hosts.yml": plugintest.LoadFixture(t, "hosts_multiple_accounts.yml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "ghp_B2xokoZVNaqxLhWzxXY0MoARZyZlgEXAMPLE",
					},
				},
				{
					NameHint: "personalUser",
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "ghp_4v7aWhddhdqyIR1RmqiRcUjTgzrNFEXAMPLE",
					},
				},
				{
					NameHint: "enterpriseUser@enterprise.github.com",
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
						fieldname.Host:  "enterprise.github.com",
					},
				},
			},
		},
		"Not import gho_ tokens from GitHub config file": {
			Files: map[string]string{
				"~/.config/gh/hosts.yml": plugintest.LoadFixture(t, "hosts_gho_token.yml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{},
		},
	})
}

func TestPersonalAccessTokenImporterConfigDir(t *testing.T) {
	// Every location holds a different token, so each case shows which file was read.
	files := map[string]string{
		"/custom/gh/hosts.yml":   "github.com:\n    oauth_token: ghp_customEXAMPLE\n",
		"/xdg/gh/hosts.yml":      "github.com:\n    oauth_token: ghp_xdgEXAMPLE\n",
		"~/.config/gh/hosts.yml": "github.com:\n    oauth_token: ghp_homeEXAMPLE\n",
	}

	for name, c := range map[string]struct {
		ghConfigDir   string
		xdgConfigHome string
		expectedToken string
	}{
		"GH_CONFIG_DIR takes precedence over XDG_CONFIG_HOME": {
			ghConfigDir:   "/custom/gh",
			xdgConfigHome: "/xdg",
			expectedToken: "ghp_customEXAMPLE",
		},
		"XDG_CONFIG_HOME takes precedence over the home directory": {
			xdgConfigHome: "/xdg",
			expectedToken: "ghp_xdgEXAMPLE",
		},
		"defaults to the home directory": {
			expectedToken: "ghp_homeEXAMPLE",
		},
	} {
		t.Setenv("GH_CONFIG_DIR", c.ghConfigDir)
		t.Setenv("XDG_CONFIG_HOME", c.xdgConfigHome)

		plugintest.TestImporter(t, PersonalAccessToken().Importer, map[string]plugintest.ImportCase{
			name: {
				Files: files,
				ExpectedCandidates: []sdk.ImportCandidate{
					{Fields: map[sdk.FieldName]string{fieldname.Token: c.expectedToken}},
				},
			},
		})
	}
}

func TestPersonalAccessTokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, PersonalAccessToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token: "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"GH_TOKEN":     "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
					"GITHUB_TOKEN": "github_pat_OYXGsaLFxgNy9msXs44LFNzg3wh0VsXRGycViVc0iKPOqczc1QKlB3ZVVrm5ESukqKR8nE3jzPBEXAMPLE",
				},
			},
		},
	})
}

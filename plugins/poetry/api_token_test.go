package poetry

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestAPITokenImporter(t *testing.T) {
	plugintest.TestImporter(t, APIToken().Importer, map[string]plugintest.ImportCase{
		"POETRY_PYPI_TOKEN_PYPI environment variable": {
			Environment: map[string]string{
				"POETRY_PYPI_TOKEN_PYPI": "pypi-AgEIcHlwaS5vcmc",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-AgEIcHlwaS5vcmc",
						fieldname.Repository: "pypi",
					},
					NameHint: "pypi",
				},
			},
		},
		"POETRY_PYPI_TOKEN_TESTPYPI environment variable": {
			Environment: map[string]string{
				"POETRY_PYPI_TOKEN_TESTPYPI": "pypi-flit123abc",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-flit123abc",
						fieldname.Repository: "testpypi",
					},
					NameHint: "testpypi",
				},
			},
		},
		"environment variable with dash": {
			Environment: map[string]string{
				"POETRY_PYPI_TOKEN_MY_REPO": "pypi-flit123abc",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-flit123abc",
						fieldname.Repository: "my_repo",
					},
					NameHint: "my_repo",
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-flit123abc",
						fieldname.Repository: "my-repo",
					},
					NameHint: "my-repo",
				},
			},
		},
		"config file macos": {
			OS: "darwin",
			Files: map[string]string{
				"~/Library/Application Support/pypoetry/auth.toml": plugintest.LoadFixture(t, "auth.toml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-fake_token_value",
						fieldname.Repository: "pypi",
					},
					NameHint: "pypi",
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-another_fake_token_value",
						fieldname.Repository: "testpypi",
					},
					NameHint: "testpypi",
				},
			},
		},
		"config file linux": {
			OS: "linux",
			Files: map[string]string{
				"~/.config/pypoetry/auth.toml": plugintest.LoadFixture(t, "auth.toml"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-fake_token_value",
						fieldname.Repository: "pypi",
					},
					NameHint: "pypi",
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      "pypi-another_fake_token_value",
						fieldname.Repository: "testpypi",
					},
					NameHint: "testpypi",
				},
			},
		},
	})
}

func TestAPITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default provisioner sets Poetry env vars": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token:      "pypi-AgEIcHlwaS5vcmc",
				fieldname.Repository: "mysecretpypi",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"POETRY_PYPI_TOKEN_MYSECRETPYPI": "pypi-AgEIcHlwaS5vcmc",
				},
			},
		},
	})
}

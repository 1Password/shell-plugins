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
						fieldname.Token: "pypi-AgEIcHlwaS5vcmc",
					},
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
						fieldname.Token: "pypi-flit123abc",
					},
				},
			},
		},
	})
}

func TestAPITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default provisioner sets Poetry env vars": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token: "pypi-AgEIcHlwaS5vcmc",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"POETRY_PYPI_TOKEN_PYPI":     "pypi-AgEIcHlwaS5vcmc",
					"POETRY_PYPI_TOKEN_TESTPYPI": "pypi-AgEIcHlwaS5vcmc",
				},
			},
		},
	})
}

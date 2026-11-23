package poetry

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestPoetryCLIProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, PoetryCLI().Uses[0].Provisioner, map[string]plugintest.ProvisionCase{
		"sets Poetry env vars": {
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

func TestPoetryCLINeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, PoetryCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"requires auth for publish": {
			Args:              []string{"publish"},
			ExpectedNeedsAuth: true,
		},
		"skips auth for help": {
			Args:              []string{"--help"},
			ExpectedNeedsAuth: false,
		},
		"skips auth for version": {
			Args:              []string{"--version"},
			ExpectedNeedsAuth: false,
		},
	})
}

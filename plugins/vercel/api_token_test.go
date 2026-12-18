package vercel

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestAPITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(
		t, APIToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
			"default": {
				ItemFields: map[sdk.FieldName]string{
					fieldname.Token: "tZk79pLyPLGgUVlkHbnLeXgl",
				},
				ExpectedOutput: sdk.ProvisionOutput{
					Environment: map[string]string{
						"VERCEL_TOKEN": "tZk79pLyPLGgUVlkHbnLeXgl",
					},
				},
			},
		},
	)
}

func TestAPITokenImporter(t *testing.T) {
	plugintest.TestImporter(
		t, APIToken().Importer, map[string]plugintest.ImportCase{
			"environment": {
				Environment: map[string]string{
					"VERCEL_TOKEN": "tZk79pLyPLGgUVlkHbnLeXgl",
				},
				ExpectedCandidates: []sdk.ImportCandidate{
					{
						Fields: map[sdk.FieldName]string{
							fieldname.Token: "tZk79pLyPLGgUVlkHbnLeXgl",
						},
					},
				},
			},
			"config file (macOS)": {
				OS: "darwin",
				Files: map[string]string{
					"~/Library/Application Support/com.vercel.cli/auth.json": plugintest.LoadFixture(t, "auth.json"),
				},
				ExpectedCandidates: []sdk.ImportCandidate{
					{
						Fields: map[sdk.FieldName]string{
							fieldname.Token: "tZk79pLyPLGgUVlkHbnLeXgl",
						},
					},
				},
			},
			"config file (Linux)": {
				OS:          "linux",
				Environment: map[string]string{"XDG_DATA_HOME": ""},
				Files: map[string]string{
					"~/.local/share/com.vercel.cli/auth.json": plugintest.LoadFixture(t, "auth.json"),
				},
				ExpectedCandidates: []sdk.ImportCandidate{
					{
						Fields: map[sdk.FieldName]string{
							fieldname.Token: "tZk79pLyPLGgUVlkHbnLeXgl",
						},
					},
				},
			},
			"config file in XDG_DATA_HOME (Linux)": {
				OS:          "linux",
				Environment: map[string]string{"XDG_DATA_HOME": "/custom-data"},
				Files: map[string]string{
					"/custom-data/com.vercel.cli/auth.json": plugintest.LoadFixture(t, "auth.json"),
				},
				ExpectedCandidates: []sdk.ImportCandidate{
					{
						Fields: map[sdk.FieldName]string{
							fieldname.Token: "tZk79pLyPLGgUVlkHbnLeXgl",
						},
					},
				},
			},
			"config file in ~/.config (Linux)": {
				OS:          "linux",
				Environment: map[string]string{"XDG_DATA_HOME": ""},
				Files: map[string]string{
					"~/.config/com.vercel.cli/auth.json": plugintest.LoadFixture(t, "auth.json"),
				},
				ExpectedCandidates: []sdk.ImportCandidate{
					{
						Fields: map[sdk.FieldName]string{
							fieldname.Token: "tZk79pLyPLGgUVlkHbnLeXgl",
						},
					},
				},
			},
		},
	)
}

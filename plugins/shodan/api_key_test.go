package shodan

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestAPIKeyProvisioner(t *testing.T) {
	for _, tc := range []struct {
		name, path string
		legacy     bool
	}{
		{"default", "~/.config/shodan/api_key", false},
		{"legacy directory", "~/.shodan/api_key", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			home := t.TempDir()
			t.Setenv("HOME", home)
			t.Setenv("USERPROFILE", home)
			if tc.legacy {
				if err := os.Mkdir(filepath.Join(home, ".shodan"), 0700); err != nil {
					t.Fatal(err)
				}
			}
			plugintest.TestProvisioner(t, APIKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
				"default": {
					ItemFields: map[sdk.FieldName]string{
						fieldname.APIKey: "ddXfzwQOIjTaaxGMzcxXYR6Q0EXAMPLE",
					},
					ExpectedOutput: sdk.ProvisionOutput{
						Files: map[string]sdk.OutputFile{
							tc.path: {Contents: []byte("ddXfzwQOIjTaaxGMzcxXYR6Q0EXAMPLE")},
						},
					},
				},
			})
		})
	}
}

func TestAPIKeyImporter(t *testing.T) {
	plugintest.TestImporter(t, APIKey().Importer, map[string]plugintest.ImportCase{
		"config file": {
			Files: map[string]string{
				"~/.config/shodan/api_key": plugintest.LoadFixture(t, "api_key"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "ddXfzwQOIjTaaxGMzcxXYR6Q0EXAMPLE",
					},
				},
			},
		},
		"legacy config file": {
			Files: map[string]string{
				"~/.shodan/api_key": plugintest.LoadFixture(t, "api_key"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.APIKey: "ddXfzwQOIjTaaxGMzcxXYR6Q0EXAMPLE",
					},
				},
			},
		},
	})
}

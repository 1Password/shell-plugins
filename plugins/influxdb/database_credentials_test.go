package influxdb

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
	"github.com/stretchr/testify/require"
)

func TestDatabaseCredentialsProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, DatabaseCredentials().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Host:         "https://us-west-2-1.aws.cloud2.influxdata.com",
				fieldname.Organization: "1Password.com",
				fieldname.AccessToken:  "BHsmEerxKV2yDaNNv31lPHMEXAMPLE",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"INFLUX_HOST":  "https://us-west-2-1.aws.cloud2.influxdata.com",
					"INFLUX_ORG":   "1Password.com",
					"INFLUX_TOKEN": "BHsmEerxKV2yDaNNv31lPHMEXAMPLE",
				},
			},
		},
	})
}

func TestDatabaseCredentialsImporter(t *testing.T) {
	// Keep the environment the tests run in from changing what is imported.
	for _, envVar := range []string{"INFLUX_HOST", "INFLUX_ORG", "INFLUX_TOKEN", "INFLUX_CONFIGS_PATH"} {
		t.Setenv(envVar, "")
	}

	// The password config is skipped: it has a username and password instead of a token.
	configFileCandidates := []sdk.ImportCandidate{
		{
			Fields: map[sdk.FieldName]string{
				fieldname.Host:         "http://localhost:8086",
				fieldname.Organization: "example-org",
				fieldname.AccessToken:  "BHsmEerxKV2yDaNNv31lPHMEXAMPLE",
			},
		},
		{
			NameHint: "cloud",
			Fields: map[sdk.FieldName]string{
				fieldname.Host:         "https://us-west-2-1.aws.cloud2.influxdata.com",
				fieldname.Organization: "1Password.com",
				fieldname.AccessToken:  "q7RtZc0WmYx4LkV9sJd2uNbEXAMPLE==",
			},
		},
	}

	plugintest.TestImporter(t, DatabaseCredentials().Importer, map[string]plugintest.ImportCase{
		"environment": {
			Environment: map[string]string{
				"INFLUX_HOST":  "https://us-west-2-1.aws.cloud2.influxdata.com",
				"INFLUX_ORG":   "1Password.com",
				"INFLUX_TOKEN": "BHsmEerxKV2yDaNNv31lPHMEXAMPLE",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Host:         "https://us-west-2-1.aws.cloud2.influxdata.com",
						fieldname.Organization: "1Password.com",
						fieldname.AccessToken:  "BHsmEerxKV2yDaNNv31lPHMEXAMPLE",
					},
				},
			},
		},
		"config file": {
			Files: map[string]string{
				"~/.influxdbv2/configs": plugintest.LoadFixture(t, "configs"),
			},
			ExpectedCandidates: configFileCandidates,
		},
	})

	t.Setenv("INFLUX_CONFIGS_PATH", "/custom/influx-configs")
	plugintest.TestImporter(t, DatabaseCredentials().Importer, map[string]plugintest.ImportCase{
		"INFLUX_CONFIGS_PATH takes precedence over the default path": {
			Files: map[string]string{
				"/custom/influx-configs": plugintest.LoadFixture(t, "configs"),
				"~/.influxdbv2/configs":  "[other]\n  url = \"http://localhost:8086\"\n  token = \"homeEXAMPLE\"\n  org = \"home\"\n",
			},
			ExpectedCandidates: configFileCandidates,
		},
	})
}

// influx doesn't expand a literal ~ in INFLUX_CONFIGS_PATH, so it is a path relative to the working directory.
func TestDatabaseCredentialsImporterLiteralTilde(t *testing.T) {
	for _, envVar := range []string{"INFLUX_HOST", "INFLUX_ORG", "INFLUX_TOKEN"} {
		t.Setenv(envVar, "")
	}
	t.Setenv("INFLUX_CONFIGS_PATH", "~/configs")

	workDir := t.TempDir()
	t.Chdir(workDir)
	require.NoError(t, os.Mkdir(filepath.Join(workDir, "~"), 0700))
	require.NoError(t, os.WriteFile(filepath.Join(workDir, "~", "configs"), []byte("[work]\n  token = \"workDirEXAMPLE\"\n"), 0600))

	plugintest.TestImporter(t, DatabaseCredentials().Importer, map[string]plugintest.ImportCase{
		"reads the working directory, not the home directory": {
			Files: map[string]string{
				"~/configs": "[home]\n  token = \"homeEXAMPLE\"\n",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					NameHint: "work",
					Fields: map[sdk.FieldName]string{
						fieldname.AccessToken: "workDirEXAMPLE",
					},
				},
			},
		},
	})
}

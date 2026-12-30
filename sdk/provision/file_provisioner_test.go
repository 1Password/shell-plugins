package provision

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestSetOutputDirAsEnvVar(t *testing.T) {
	provisioner := TempFile(
		FieldAsFile("Config"),
		Filename("config.yaml"),
		SetOutputDirAsEnvVar("OUTPUT_DIR"),
	)

	plugintest.TestProvisioner(t, provisioner, map[string]plugintest.ProvisionCase{
		"sets_output_dir_env_var": {
			ItemFields: map[sdk.FieldName]string{"Config": ""},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{"OUTPUT_DIR": "/tmp"},
				Files: map[string]sdk.OutputFile{
					"/tmp/config.yaml": {Contents: []byte("")},
				},
			},
		},
	})
}

func TestFileArgumentOrder(t *testing.T) {
	for _, tc := range []struct {
		name   string
		option FileOption
		want   []string
	}{
		{"append", AddArgs("--config", "{{ .Path }}"), []string{"tool", "db", "--config", "/tmp/file"}},
		{"prepend", PrependArgs("--config", "{{ .Path }}"), []string{"tool", "--config", "/tmp/file", "db"}},
	} {
		plugintest.TestProvisioner(t, TempFile(FieldAsFile("Config"), Filename("file"), tc.option), map[string]plugintest.ProvisionCase{
			tc.name: {
				ItemFields:  map[sdk.FieldName]string{"Config": "dummy"},
				CommandLine: []string{"tool", "db"},
				ExpectedOutput: sdk.ProvisionOutput{
					CommandLine: tc.want,
					Files:       map[string]sdk.OutputFile{"/tmp/file": {Contents: []byte("dummy")}},
				},
			},
		})
	}
}

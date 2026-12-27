package wiz

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestSecretKey(t *testing.T) {
	env := map[string]string{"WIZ_CLIENT_ID": "idEXAMPLE", "WIZ_CLIENT_SECRET": "secretEXAMPLE"}
	fields := map[sdk.FieldName]string{"Client ID": "idEXAMPLE", fieldname.ClientSecret: "secretEXAMPLE"}
	plugintest.TestImporter(t, SecretKey().Importer, map[string]plugintest.ImportCase{
		"pair":        {Environment: env, ExpectedCandidates: []sdk.ImportCandidate{{Fields: fields}}},
		"id only":     {ExpectedCandidates: []sdk.ImportCandidate{{Fields: map[sdk.FieldName]string{clientID: "idEXAMPLE"}}}, Environment: map[string]string{"WIZ_CLIENT_ID": "idEXAMPLE"}},
		"secret only": {ExpectedCandidates: []sdk.ImportCandidate{{Fields: map[sdk.FieldName]string{fieldname.ClientSecret: "secretEXAMPLE"}}}, Environment: map[string]string{"WIZ_CLIENT_SECRET": "secretEXAMPLE"}},
		"empty":       {},
	})
	plugintest.TestProvisioner(t, SecretKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"pair": {ItemFields: fields, ExpectedOutput: sdk.ProvisionOutput{Environment: env}},
	})
}

func TestWizCLI(t *testing.T) {
	plugintest.TestNeedsAuth(t, WizCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"scan dir .":                         {Args: []string{"scan", "dir", "."}, ExpectedNeedsAuth: true},
		"scan vm id":                         {Args: []string{"scan", "vm", "id"}, ExpectedNeedsAuth: true},
		"scan vm-image id":                   {Args: []string{"scan", "vm-image", "id"}, ExpectedNeedsAuth: true},
		"scan container-image image":         {Args: []string{"scan", "container-image", "image"}, ExpectedNeedsAuth: true},
		"tag image":                          {Args: []string{"tag", "image"}, ExpectedNeedsAuth: true},
		"empty":                              {Args: []string{}, ExpectedNeedsAuth: false},
		"install":                            {Args: []string{"install"}, ExpectedNeedsAuth: false},
		"uninstall":                          {Args: []string{"uninstall"}, ExpectedNeedsAuth: false},
		"version":                            {Args: []string{"version"}, ExpectedNeedsAuth: false},
		"scan":                               {Args: []string{"scan"}, ExpectedNeedsAuth: false},
		"scan dir --help":                    {Args: []string{"scan", "dir", "--help"}, ExpectedNeedsAuth: false},
		"tag -h":                             {Args: []string{"tag", "-h"}, ExpectedNeedsAuth: false},
		"scan dir . --use-device-code":       {Args: []string{"scan", "dir", ".", "--use-device-code"}, ExpectedNeedsAuth: false},
		"tag image --client-id=example":      {Args: []string{"tag", "image", "--client-id=example"}, ExpectedNeedsAuth: false},
		"scan dir . --client-secret example": {Args: []string{"scan", "dir", ".", "--client-secret", "example"}, ExpectedNeedsAuth: false},
	})
}

package shopify

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestCLITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, AccessKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token: "shptka_ql5v31c1kcuozk8lfdfqvuvfzexample",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{"SHOPIFY_CLI_THEME_TOKEN": "shptka_ql5v31c1kcuozk8lfdfqvuvfzexample"},
			},
		},
	})
}

func TestThemeImporter(t *testing.T) {
	plugintest.TestImporter(t, AccessKey().Importer, map[string]plugintest.ImportCase{
		"environment": {Environment: map[string]string{"SHOPIFY_CLI_THEME_TOKEN": "dummyEXAMPLE"}, ExpectedCandidates: []sdk.ImportCandidate{{Fields: map[sdk.FieldName]string{fieldname.Token: "dummyEXAMPLE"}}}},
		"empty":       {},
	})
}

func TestThemeNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, ShopifyThemeCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"theme dev":  {Args: []string{"theme", "dev"}, ExpectedNeedsAuth: true},
		"list":       {Args: []string{"theme", "list"}, ExpectedNeedsAuth: true},
		"metafields": {Args: []string{"theme", "metafields", "pull"}, ExpectedNeedsAuth: true},
		"local":      {Args: []string{"theme", "check"}},
		"help":       {Args: []string{"theme", "push", "--help"}},
		"app":        {Args: []string{"app", "deploy"}},
		"bare":       {Args: []string{"theme"}},
		"explicit":   {Args: []string{"theme", "push", "--password", "dummyEXAMPLE"}},
		"inline":     {Args: []string{"theme", "push", "--password=dummyEXAMPLE"}},
	})
}

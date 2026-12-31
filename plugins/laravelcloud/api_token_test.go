package laravelcloud

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestAPITokenProvisioner(t *testing.T) {
	plugintest.TestProvisioner(t, APIToken().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Token: "12345|aB3dE5gH7jK9mN1pQ3sT5vW7yZ9bC1dF3gH5jK7mN9pEXAMPLE",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"LARAVEL_CLOUD_TOKEN": "12345|aB3dE5gH7jK9mN1pQ3sT5vW7yZ9bC1dF3gH5jK7mN9pEXAMPLE",
				},
			},
		},
	})
}

func TestAPITokenImporter(t *testing.T) {
	plugintest.TestImporter(t, APIToken().Importer, map[string]plugintest.ImportCase{
		"environment": {
			Environment: map[string]string{
				"LARAVEL_CLOUD_TOKEN": "12345|aB3dE5gH7jK9mN1pQ3sT5vW7yZ9bC1dF3gH5jK7mN9pEXAMPLE",
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "12345|aB3dE5gH7jK9mN1pQ3sT5vW7yZ9bC1dF3gH5jK7mN9pEXAMPLE",
					},
				},
			},
		},
		"config file with several organizations": {
			Files: map[string]string{
				"~/.config/cloud/config.json": plugintest.LoadFixture(t, "config.json"),
			},
			ExpectedCandidates: []sdk.ImportCandidate{
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "12345|aB3dE5gH7jK9mN1pQ3sT5vW7yZ9bC1dF3gH5jK7mN9pEXAMPLE",
					},
				},
				{
					Fields: map[sdk.FieldName]string{
						fieldname.Token: "67890|zY9xW7vU5tS3rQ1pN9mL7kJ5hG3fD1sA9zX7cV5bN3mEXAMPLE",
					},
				},
			},
		},
	})
}

func TestNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, LaravelCloudCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"yes for deploy":           {Args: []string{"deploy"}, ExpectedNeedsAuth: true},
		"yes for application:list": {Args: []string{"application:list"}, ExpectedNeedsAuth: true},
		"no for auth":              {Args: []string{"auth"}, ExpectedNeedsAuth: false},
		"yes for auth:token":       {Args: []string{"auth:token", "--list"}, ExpectedNeedsAuth: true},
		"no for self-update":       {Args: []string{"self-update"}, ExpectedNeedsAuth: false},
		"no without args":          {Args: []string{}, ExpectedNeedsAuth: false},
		"no for help":              {Args: []string{"deploy", "--help"}, ExpectedNeedsAuth: false},
	})
}

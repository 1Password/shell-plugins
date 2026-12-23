package shopify

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func AccessKey() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.CLIToken,
		DocsURL:       sdk.URL("https://shopify.dev/docs/storefronts/themes/tools/theme-access"),
		ManagementURL: sdk.URL("https://apps.shopify.com/theme-access"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Token,
				MarkdownDescription: "Token used to authenticate to Shopify Themes.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 39,
					Prefix: "shptka_",
					Charset: schema.Charset{
						Lowercase: true,
						Digits:    true,
					},
				},
			},
		},
		Importer:           importer.TryEnvVarPair(themeTokenMapping),
		DefaultProvisioner: provision.EnvVars(themeTokenMapping),
	}
}

var themeTokenMapping = map[string]sdk.FieldName{"SHOPIFY_CLI_THEME_TOKEN": fieldname.Token}

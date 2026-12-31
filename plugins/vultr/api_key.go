package vultr

import (
	"context"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func APIKey() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.APIKey,
		DocsURL:       sdk.URL("https://www.vultr.com/api/#section/Authentication"),
		ManagementURL: sdk.URL("https://my.vultr.com/settings/#settingsapi"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.APIKey,
				MarkdownDescription: "API Key used to authenticate to Vultr.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 36,
					Charset: schema.Charset{
						Uppercase: true,
						Digits:    true,
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			TryVultrConfigFile("~/.vultr-cli.yaml"),
			importer.MacOnly(
				TryVultrConfigFile("~/Library/Application Support/vultr-cli.yaml"),
			),
			importer.LinuxOnly(
				TryVultrConfigFile("~/.config/vultr-cli.yaml"),
			),
		),
	}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"VULTR_API_KEY": fieldname.APIKey,
}

func TryVultrConfigFile(path string) sdk.Importer {
	return importer.TryFile(path, func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config Config
		if err := contents.ToYAML(&config); err != nil {
			out.AddError(err)
			return
		}

		if config.APIKey == "" {
			return
		}

		out.AddCandidate(sdk.ImportCandidate{
			Fields: map[sdk.FieldName]string{
				fieldname.APIKey: config.APIKey,
			},
		})
	})
}

type Config struct {
	APIKey string `yaml:"api-key"`
}

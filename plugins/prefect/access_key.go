package prefect

import (
	"context"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func AccessKey() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.AccessKey,
		DocsURL:       sdk.URL("https://www.prefect.io/docs/v3/how-to-guides/cloud/manage-users/api-keys"),
		ManagementURL: sdk.URL("https://app.prefect.cloud/my/api-keys"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.APIKey,
				MarkdownDescription: "Key used to authenticate to Prefect.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 40,
					Prefix: "pnu_",
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Digits:    true,
					},
				},
			},
			{
				Name:                fieldname.URL,
				MarkdownDescription: "URL for the Prefect workspace.",
				Secret:              false,
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			TryPrefectConfigFile("~/.prefect/profiles.toml"),
		)}
}

func TryPrefectConfigFile(path string) sdk.Importer {
	return importer.TryFile(path, func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config Config
		if err := contents.ToTOML(&config); err != nil {
			out.AddError(err)
			return
		}

		for profileName, configProfile := range config.Profiles {
			if configProfile.APIKey == "" || configProfile.URL == "" {
				continue
			}
			out.AddCandidate(sdk.ImportCandidate{
				Fields: map[sdk.FieldName]string{
					fieldname.APIKey: configProfile.APIKey,
					fieldname.URL:    configProfile.URL,
				},
				NameHint: importer.SanitizeNameHint(profileName),
			})
		}
	})
}

type ConfigProfile struct {
	URL    string `toml:"PREFECT_API_URL"`
	APIKey string `toml:"PREFECT_API_KEY"`
}

type Config struct {
	Profiles map[string]ConfigProfile `toml:"profiles"`
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"PREFECT_API_KEY": fieldname.APIKey,
	"PREFECT_API_URL": fieldname.URL,
}

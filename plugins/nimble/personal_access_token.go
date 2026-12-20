package nimble

import (
	"context"
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func PersonalAccessToken() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.PersonalAccessToken,
		DocsURL:       sdk.URL("https://github.com/nim-lang/nimble"),
		ManagementURL: sdk.URL("https://github.com/settings/tokens"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Token,
				MarkdownDescription: "Token used to authenticate to GitHub.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 40,
					Prefix: "ghp_",
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Digits:    true,
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(nimbleDefaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(nimbleDefaultEnvVarMapping),
			TryNimbleConfigFile(),
		),
	}
}

var nimbleDefaultEnvVarMapping = map[string]sdk.FieldName{
	"NIMBLE_GITHUB_API_TOKEN": fieldname.Token,
}

func TryNimbleConfigFile() sdk.Importer {
	return importer.TryFile("~/.nimble/github_api_token", func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		token := strings.TrimSpace(contents.ToString())
		if token == "" {
			return
		}
		out.AddCandidate(sdk.ImportCandidate{Fields: map[sdk.FieldName]string{fieldname.Token: token}})
	})
}

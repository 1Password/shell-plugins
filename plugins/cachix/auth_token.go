package cachix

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

func AuthToken() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.AuthToken,
		DocsURL:       sdk.URL("https://docs.cachix.org/getting-started#authenticating"),
		ManagementURL: sdk.URL("https://app.cachix.org/personal-auth-tokens"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Token,
				MarkdownDescription: "Token used to authenticate to Cachix.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					// The tokens are JWT's.
					Charset: schema.Charset{
						Uppercase: true,
						Lowercase: true,
						Digits:    true,
						Specific:  []rune{'.', '-', '_'},
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			TryCachixConfigFile(),
		)}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"CACHIX_AUTH_TOKEN": fieldname.Token,
}

func TryCachixConfigFile() sdk.Importer {
	return importer.TryFile("~/.config/cachix/cachix.dhall", func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var token string

		fileString := contents.ToString()
		// Remove spaces to make parsing simpler
		fileString = strings.Join(strings.Fields(fileString), "")
		// The dhall config file contains a single block with variables inside
		fileString = strings.TrimPrefix(fileString, "{")
		fileString = strings.TrimSuffix(fileString, "}")
		// Split fields into separate strings
		keyVals := strings.Split(fileString, ",")

		for i := range keyVals {
			key, val, ok := strings.Cut(keyVals[i], "=")
			if !ok {
				continue
			}
			val = strings.Trim(val, "\"")
			if key == "authToken" {
				token = val
			}
		}

		if token == "" {
			return
		}

		out.AddCandidate(sdk.ImportCandidate{
			Fields: map[sdk.FieldName]string{
				fieldname.Token: token,
			},
		})
	})
}

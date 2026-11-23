package poetry

import (
	"context"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

// TryPoetryConfigFile returns an importer that scans the poetry CLI configuration file for API tokens.
func TryPoetryConfigFile() sdk.Importer {
	return importer.TryFile("~/.config/pypoetry/auth.toml", func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config PoetryAuthConfig
		if err := contents.ToTOML(&config); err != nil {
			out.AddError(err)
			return
		}

		for repo, token := range config.PypiToken.TokenFor {
			if token == "" {
				continue
			}

			out.AddCandidate(sdk.ImportCandidate{
				Fields: map[sdk.FieldName]string{
					fieldname.Token: token,
				},
				NameHint: importer.SanitizeNameHint(repo),
			})
		}
	})
}

type PoetryPypiTokenConfig struct {
	TokenFor map[string]string
}

type PoetryAuthConfig struct {
	PypiToken PoetryPypiTokenConfig `toml:"pypi-token"`
}

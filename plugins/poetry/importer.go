package poetry

import (
	"context"
	"os"
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TryPoetryEnvVars() sdk.Importer {
	return func(ctx context.Context, in sdk.ImportInput, out *sdk.ImportOutput) {
		prefix := "POETRY_PYPI_TOKEN_"

		for _, envVar := range os.Environ() {
			// Split into key and value
			key := envVar
			value := ""
			if before, after, ok := strings.Cut(envVar, "="); ok {
				key = before
				value = after
			}

			if after, ok := strings.CutPrefix(key, prefix); ok {
				repo := strings.ToLower(after)
				attempt := out.NewAttempt(importer.SourceEnvVars(key))
				attempt.AddCandidate(sdk.ImportCandidate{
					Fields: map[sdk.FieldName]string{
						fieldname.Token:      value,
						fieldname.Repository: repo,
					},
					NameHint: importer.SanitizeNameHint(repo),
				})
				repoWithDashes := strings.ReplaceAll(repo, "_", "-")
				if repoWithDashes != repo {
					attempt.AddCandidate(sdk.ImportCandidate{
						Fields: map[sdk.FieldName]string{
							fieldname.Token:      value,
							fieldname.Repository: repoWithDashes,
						},
						NameHint: importer.SanitizeNameHint(repoWithDashes),
					})
				}
			}
		}
	}
}

// TryPoetryConfigFile returns an importer that scans the poetry CLI configuration file for API tokens.
func TryPoetryConfigFile(path string) sdk.Importer {
	return importer.TryFile(path, func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config map[string]interface{}
		if err := contents.ToTOML(&config); err != nil {
			out.AddError(err)
			return
		}

		pypiToken := config["pypi-token"].(map[string]interface{})

		for repo, token := range pypiToken {
			tokenStr := token.(string)
			if tokenStr == "" {
				continue
			}

			out.AddCandidate(sdk.ImportCandidate{
				Fields: map[sdk.FieldName]string{
					fieldname.Token:      tokenStr,
					fieldname.Repository: repo,
				},
				NameHint: importer.SanitizeNameHint(repo),
			})
		}
	})
}

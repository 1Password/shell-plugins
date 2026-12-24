package heroku

import (
	"bufio"
	"context"
	"strings"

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
		DocsURL:       sdk.URL("https://devcenter.heroku.com/articles/authentication"),
		ManagementURL: sdk.URL("https://dashboard.heroku.com/account"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.APIKey,
				MarkdownDescription: "API Key used to authenticate to Heroku.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 36,
					Charset: schema.Charset{
						Lowercase: true,
						Digits:    true,
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(map[string]sdk.FieldName{
			"HEROKU_API_KEY": fieldname.APIKey,
		}),
		Importer: importer.TryAll(
			importer.TryAllEnvVars(fieldname.APIKey, "HEROKU_API_KEY"),
			TryNetrcFile(),
		),
	}
}

// TryNetrcFile tries to find Heroku API keys in the ~/.netrc file
func TryNetrcFile() sdk.Importer {
	return importer.TryFile("~/.netrc", func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		s := bufio.NewScanner(strings.NewReader(string(contents)))
		var machine, login, password string
		inMacdef := false
		for s.Scan() {
			line := s.Text()
			if inMacdef {
				if strings.TrimSpace(line) == "" {
					inMacdef = false
				}
				continue
			}
			words := strings.Fields(line)
			for i := 0; i < len(words); i++ {
				// A # where a keyword is expected starts a comment; values may contain #
				if strings.HasPrefix(words[i], "#") {
					break
				}
				switch words[i] {
				case "machine":
					if i+1 < len(words) {
						machine, login, password = words[i+1], "", ""
						i++
					}
				case "default":
					machine, login, password = "", "", ""
				case "login":
					if i+1 < len(words) {
						login = words[i+1]
						i++
					}
				case "password":
					if i+1 < len(words) {
						password = words[i+1]
						i++
					}
				case "account":
					if i+1 < len(words) {
						i++
					}
				case "macdef":
					inMacdef = true
					i = len(words)
				}
				if login != "" && password != "" && machine != "" {
					if machine == "api.heroku.com" || machine == "git.heroku.com" {
						out.AddCandidate(sdk.ImportCandidate{
							NameHint: importer.SanitizeNameHint(login),
							Fields: map[sdk.FieldName]string{
								fieldname.APIKey: password,
							},
						})
					}
					machine, login, password = "", "", ""
				}
			}
		}
	})
}

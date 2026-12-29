package heroku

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
		var machine, login, password string
		rest := string(contents)
		for {
			rest = strings.TrimSpace(rest)
			if rest == "" {
				return
			}
			// A # where a keyword is expected starts a comment; values may contain #
			if strings.HasPrefix(rest, "#") {
				_, rest, _ = strings.Cut(rest, "\n")
				continue
			}

			var keyword, value string
			var ok bool
			keyword, rest, ok = nextNetrcToken(rest)
			switch keyword {
			case "machine", "login", "password", "account":
				value, rest, ok = nextNetrcToken(rest)
			}
			if !ok {
				// Stop here, because text inside a malformed value could be read as another entry
				return
			}

			switch keyword {
			case "machine":
				machine, login, password = value, "", ""
			case "default":
				machine, login, password = "", "", ""
			case "login":
				login = value
			case "password":
				password = value
			case "macdef":
				// A macro definition ends at the first blank line
				_, rest, _ = strings.Cut(rest, "\n")
				for line := rest; strings.TrimSpace(line) != ""; {
					line, rest, _ = strings.Cut(rest, "\n")
				}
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
	})
}

// nextNetrcToken returns the next token on the current line and the text after it. The token is empty if there is none
// left on the line. A token in double quotes can contain whitespace, newlines and backslash escapes. If its quotes are
// malformed, the end of the token is unknown and ok is false.
func nextNetrcToken(s string) (token string, rest string, ok bool) {
	s = strings.TrimLeft(s, " \t\r")
	if !strings.HasPrefix(s, `"`) {
		end := strings.IndexAny(s, " \t\r\n")
		if end == -1 {
			end = len(s)
		}
		return s[:end], s[end:], true
	}

	var value strings.Builder
	for i := 1; i < len(s); i++ {
		switch {
		case s[i] == '"':
			rest = s[i+1:]
			if rest != "" && !strings.ContainsAny(rest[:1], " \t\r\n") {
				return "", "", false
			}
			return value.String(), rest, true
		case s[i] == '\\' && i+1 < len(s):
			i++
		}
		value.WriteByte(s[i])
	}
	return "", "", false
}

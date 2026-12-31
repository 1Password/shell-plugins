package github

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func PersonalAccessToken() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.PersonalAccessToken,
		DocsURL:       sdk.URL("https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/creating-a-personal-access-token"),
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
			{
				Name:                fieldname.Host,
				MarkdownDescription: "The GitHub host to authenticate to. Defaults to 'github.com'.",
				Optional:            true,
			},
		},
		DefaultProvisioner: GitHubCLIProvisioner{},
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			importer.TryAllEnvVars(fieldname.Token, "GH_TOKEN", "GITHUB_PAT"),
			importer.TryEnvVarPair(map[string]sdk.FieldName{
				"GH_HOST":             fieldname.Host,
				"GH_ENTERPRISE_TOKEN": fieldname.Token,
			}),
			importer.TryEnvVarPair(map[string]sdk.FieldName{
				"GH_HOST":                 fieldname.Host,
				"GITHUB_ENTERPRISE_TOKEN": fieldname.Token,
			}),
			importer.TryEnvVarPair(map[string]sdk.FieldName{
				"GH_HOST":  fieldname.Host,
				"GH_TOKEN": fieldname.Token,
			}),
			importer.TryEnvVarPair(map[string]sdk.FieldName{
				"GH_HOST":      fieldname.Host,
				"GITHUB_TOKEN": fieldname.Token,
			}),
			TryGitHubConfigFile(),
		),
	}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"GITHUB_TOKEN": fieldname.Token,
}

type Config struct {
	Token string `yaml:"oauth_token"`
	// Users holds every account logged in to the host. The top-level token only belongs to the active one.
	Users map[string]struct {
		Token string `yaml:"oauth_token"`
	} `yaml:"users"`
}

// hostsPath returns the path of the hosts.yml file gh reads, using the same precedence as gh.
func hostsPath() string {
	var path string
	if ghConfigDir := os.Getenv("GH_CONFIG_DIR"); ghConfigDir != "" {
		path = filepath.Join(ghConfigDir, "hosts.yml")
	} else if xdgConfigHome := os.Getenv("XDG_CONFIG_HOME"); xdgConfigHome != "" {
		path = filepath.Join(xdgConfigHome, "gh", "hosts.yml")
	} else {
		return "~/.config/gh/hosts.yml"
	}

	// gh doesn't expand ~ in these variables, but importer.TryFile does.
	if strings.HasPrefix(path, "~/") {
		return "./" + path
	}
	return path
}

func TryGitHubConfigFile() sdk.Importer {
	return importer.TryFile(hostsPath(), func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config map[string]Config
		if err := contents.ToYAML(&config); err != nil {
			out.AddError(err)
			return
		}

		for host, values := range config {
			addGitHubConfigCandidate(out, host, "", values.Token)

			for user, account := range values.Users {
				// The active account's token is already added above.
				if account.Token == values.Token {
					continue
				}

				addGitHubConfigCandidate(out, host, user, account.Token)
			}
		}
	})
}

// addGitHubConfigCandidate adds the token if it is a personal access token. The user is only set for inactive accounts.
func addGitHubConfigCandidate(out *sdk.ImportAttempt, host, user, token string) {
	if !strings.HasPrefix(token, "ghp_") && !strings.HasPrefix(token, "github_pat_") {
		return
	}

	candidate := sdk.ImportCandidate{
		NameHint: user,
		Fields: map[sdk.FieldName]string{
			fieldname.Token: token,
		},
	}

	if host != "github.com" {
		candidate.NameHint = host
		if user != "" {
			candidate.NameHint = user + "@" + host
		}
		candidate.Fields[fieldname.Host] = host
	}

	out.AddCandidate(candidate)
}

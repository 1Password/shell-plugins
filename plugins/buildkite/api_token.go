package buildkite

import (
	"context"
	"os"
	"path/filepath"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func APIToken() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.APIToken,
		DocsURL:       sdk.URL("https://buildkite.com/docs/platform/cli"),
		ManagementURL: sdk.URL("https://buildkite.com/user/api-access-tokens"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Organization,
				MarkdownDescription: "Organization slug for your Buildkite account.",
			},
			{
				Name:                fieldname.Token,
				MarkdownDescription: "API Token used to authenticate with Buildkite.",
				Secret:              true,
				Composition: &schema.ValueComposition{
					Length: 45,
					Prefix: "bkua_",
					Charset: schema.Charset{
						Lowercase: true,
						Digits:    true,
					},
				},
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			importBuildkiteConfig,
		)}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"BUILDKITE_ORGANIZATION_SLUG": fieldname.Organization,
	"BUILDKITE_API_TOKEN":         fieldname.Token,
}

// Older bk configs can contain plaintext tokens alongside organizations
// whose credentials are managed by the operating system.
func importBuildkiteConfig(ctx context.Context, in sdk.ImportInput, out *sdk.ImportOutput) {
	path := "~/.config/bk.yaml"
	if dir := os.Getenv("XDG_CONFIG_HOME"); dir != "" {
		path = filepath.Join(dir, "bk.yaml")
	}
	importer.TryFile(path, func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var config Config
		if err := contents.ToYAML(&config); err != nil {
			out.AddError(err)
			return
		}

		for organizationSlug, organization := range config.Organizations {
			if organizationSlug == "" || organization.Token == "" {
				continue
			}

			out.AddCandidate(sdk.ImportCandidate{
				Fields: map[sdk.FieldName]string{
					fieldname.Token:        organization.Token,
					fieldname.Organization: organizationSlug,
				},
				NameHint: importer.SanitizeNameHint(organizationSlug),
			})
		}
	})(ctx, in, out)
}

type Config struct {
	Organizations map[string]Organization `yaml:"organizations"`
}

type Organization struct {
	Token string `yaml:"api_token"`
}

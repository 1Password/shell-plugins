package cf

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

// CloudflareCLI is cf, the Cloudflare CLI for the public Cloudflare API and Workers projects.
func CloudflareCLI() schema.Executable {
	return schema.Executable{
		Name:    "Cloudflare CLI",
		Runs:    []string{"cf"},
		DocsURL: sdk.URL("https://developers.cloudflare.com/cf/"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.NotWithoutArgs(),
			// Command search, docs search, request schemas and shell completion run without credentials.
			needsauth.NotForCommand("cli"),
			needsauth.NotForCommand("docs"),
			needsauth.NotForCommand("schema"),
			needsauth.NotForCommand("complete"),
			// Dry runs print the request without sending it, and --local works on local data only.
			needsauth.NotWhenContainsArgs("--dry-run"),
			needsauth.NotWhenContainsArgs("--local"),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.APIToken,
			},
		},
	}
}

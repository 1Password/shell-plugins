package laravelcloud

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func LaravelCloudCLI() schema.Executable {
	return schema.Executable{
		Name:    "Laravel Cloud CLI",
		Runs:    []string{"cloud"},
		DocsURL: sdk.URL("https://cloud.laravel.com/docs/api/cli"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.NotWithoutArgs(),
			needsauth.NotForCommand("auth"),
			needsauth.NotForCommand("completions"),
			needsauth.NotForCommand("skills:install"),
			needsauth.NotForCommand("self-update"),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.APIToken,
			},
		},
	}
}

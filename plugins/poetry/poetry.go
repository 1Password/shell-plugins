package poetry

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func PoetryCLI() schema.Executable {
	return schema.Executable{
		Name:    "Poetry",
		Runs:    []string{"poetry"},
		DocsURL: sdk.URL("https://python-poetry.org/docs/"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.ForCommand("publish"),
		),
		Uses: []schema.CredentialUsage{
			{
				Name:        credname.APIToken,
				Provisioner: PoetryProvisioner(),
			},
		},
	}
}

package shodan

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func ShodanCLI() schema.Executable {
	return schema.Executable{
		Name:    "Shodan Command-Line Interface",
		Runs:    []string{"shodan"},
		DocsURL: sdk.URL("https://cli.shodan.io"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.NotWithoutArgs(),
			needsauth.NotForCommand("init"),
			needsauth.NotForCommand("parse"),
			needsauth.NotForCommand("convert"),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.APIKey,
			},
		},
	}
}

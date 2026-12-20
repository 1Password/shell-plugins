package ploi

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func PloiCLI() schema.Executable {
	return schema.Executable{
		Name:    "Ploi CLI",
		Runs:    []string{"ploi"},
		DocsURL: sdk.URL("https://developers.ploi.io/?documentation=cli"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsPloiToken,
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.APIToken,
			},
		},
	}
}

// Ploi treats an injected token as an existing login during token setup.
func needsPloiToken(in sdk.NeedsAuthenticationInput) bool {
	for _, arg := range in.CommandArgs {
		if strings.HasPrefix(arg, "-") {
			continue
		}
		switch arg {
		case "token", "list", "completion", "_complete":
			return false
		default:
			return true
		}
	}
	return false
}

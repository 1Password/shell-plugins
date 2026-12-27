package qodana

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func QodanaCLI() schema.Executable {
	return schema.Executable{
		Name:    "Qodana CLI",
		Runs:    []string{"qodana"},
		DocsURL: sdk.URL("https://www.jetbrains.com/help/qodana/quick-start.html#quickstart-prerequisites-qodana-cli"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsQodanaToken,
		),
		Uses: []schema.CredentialUsage{
			{Name: credname.APIToken},
		},
	}
}

// Match the command, since project and report paths can also be command names.
func needsQodanaToken(in sdk.NeedsAuthenticationInput) bool {
	for i := 0; i < len(in.CommandArgs); i++ {
		arg := in.CommandArgs[i]
		switch arg {
		case "--log-level":
			i++
		case "init", "scan", "send":
			return true
		default:
			if !strings.HasPrefix(arg, "-") {
				return false
			}
		}
	}
	return false
}

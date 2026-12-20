package prefect

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func PrefectCLI() schema.Executable {
	return schema.Executable{
		Name:    "Prefect",
		Runs:    []string{"prefect"},
		DocsURL: sdk.URL("https://docs.prefect.io/"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsPrefectKey,
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.AccessKey,
			},
		},
	}
}

// Environment settings override Prefect profiles. Respect explicit profile
// selection and keep the key out of local settings and login commands.
func needsPrefectKey(in sdk.NeedsAuthenticationInput) bool {
	args := in.CommandArgs
	for _, arg := range args {
		if arg == "--profile" || strings.HasPrefix(arg, "--profile=") || arg == "--show-secrets" {
			return false
		}
	}
	for len(args) > 0 && (args[0] == "--no-prompt" || args[0] == "--prompt") {
		args = args[1:]
	}
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "config", "profile", "profiles", "version":
		return false
	case "cloud":
		return len(args) > 1 && args[1] != "login" && args[1] != "logout"
	}
	return true
}

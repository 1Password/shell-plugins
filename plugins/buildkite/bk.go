package buildkite

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func BuildkiteCLI() schema.Executable {
	return schema.Executable{
		Name:    "Buildkite CLI",
		Runs:    []string{"bk"},
		DocsURL: sdk.URL("https://buildkite.com/docs/cli"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsBuildkiteToken,
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.APIToken,
			},
		},
	}
}

// Leave credential management to bk. Only auth status needs an injected token.
func needsBuildkiteToken(in sdk.NeedsAuthenticationInput) bool {
	auth := false
	for i := 0; i < len(in.CommandArgs); i++ {
		arg := in.CommandArgs[i]
		if arg == "--org" {
			i++
			continue
		}
		if strings.HasPrefix(arg, "-") {
			continue
		}
		if auth {
			return arg == "status"
		}
		switch arg {
		case "auth":
			auth = true
		case "configure", "use", "config":
			return false
		default:
			return true
		}
	}
	return false
}

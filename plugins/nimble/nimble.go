package nimble

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func nimCLI() schema.Executable {
	return schema.Executable{
		Name:    "Nimble CLI",
		Runs:    []string{"nimble"},
		DocsURL: sdk.URL("https://github.com/nim-lang/nimble"),
		NeedsAuth: needsauth.IfAll(
			isPublish,
			needsauth.NotForHelp(),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.PersonalAccessToken,
			},
		},
	}
}

// Nimble accepts global options before the command. A package named
// "publish" passed to another command must not trigger authentication.
func isPublish(in sdk.NeedsAuthenticationInput) bool {
	for _, arg := range in.CommandArgs {
		if !strings.HasPrefix(arg, "-") {
			return strings.EqualFold(strings.ReplaceAll(arg, "_", ""), "publish")
		}
	}
	return false
}

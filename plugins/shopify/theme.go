package shopify

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func ShopifyThemeCLI() schema.Executable {
	return schema.Executable{
		Name:    "Shopify CLI",
		Runs:    []string{"shopify"},
		DocsURL: sdk.URL("https://shopify.dev/docs/api/shopify-cli/theme"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsThemeToken,
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.CLIToken,
			},
		},
	}
}

// Only commands that accept a Theme Access password should receive the token.
func needsThemeToken(in sdk.NeedsAuthenticationInput) bool {
	args := in.CommandArgs
	if len(args) < 2 || args[0] != "theme" {
		return false
	}
	for _, arg := range args[2:] {
		if arg == "--password" || strings.HasPrefix(arg, "--password=") {
			return false
		}
	}
	switch args[1] {
	case "console", "delete", "dev", "duplicate", "info", "list", "open", "preview", "profile", "publish", "pull", "push", "rename", "share":
		return true
	case "metafields":
		return len(args) > 2 && args[2] == "pull"
	}
	return false
}

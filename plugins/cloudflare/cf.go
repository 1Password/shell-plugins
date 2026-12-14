package cloudflare

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func CFCLI() schema.Executable {
	return newCloudflareExecutable("Cloudflare CLI", "cf")
}

func CloudflareAliasCLI() schema.Executable {
	return newCloudflareExecutable("Cloudflare CLI (cloudflare)", "cloudflare")
}

func newCloudflareExecutable(name, command string) schema.Executable {
	return schema.Executable{
		Name:      name,
		Runs:      []string{command},
		DocsURL:   sdk.URL("https://developers.cloudflare.com/cf/"),
		NeedsAuth: cloudflareNeedsAuth(),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.APIToken,
			},
		},
	}
}

func cloudflareNeedsAuth() sdk.NeedsAuthentication {
	return needsauth.IfAll(
		needsauth.NotForHelpOrVersion(),
		needsauth.NotWithoutArgs(),
		needsauth.NotForCommand("cli"),
		needsauth.NotForCommand("schema"),
		needsauth.NotForCommand("docs"),
		needsauth.NotForCommand("complete"),
		needsauth.NotForCommand("self-update"),
		needsauth.NotForCommand("init"),
		needsauth.NotForCommand("build"),
		needsauth.NotForCommand("migrate"),
		needsauth.NotForExactArgs("auth"),
		needsauth.NotForCommand("auth", "login"),
		needsauth.NotForCommand("auth", "logout"),
		needsauth.NotForCommand("auth", "create"),
		needsauth.NotForCommand("auth", "list"),
		needsauth.NotForCommand("auth", "activate"),
		needsauth.NotForCommand("auth", "deactivate"),
		needsauth.NotForCommand("auth", "delete"),
		notForAlternateAuthFlags(),
	)
}

// notForAlternateAuthFlags skips token injection when the user explicitly selects
// an OAuth profile (--profile) or throwaway account (--temporary-account) before "--",
// because CLOUDFLARE_API_TOKEN takes higher precedence than --profile in cf.
func notForAlternateAuthFlags() sdk.NeedsAuthentication {
	return func(in sdk.NeedsAuthenticationInput) bool {
		for _, arg := range in.CommandArgs {
			if arg == "--" {
				break
			}
			if arg == "--profile" || strings.HasPrefix(arg, "--profile=") || arg == "--temporary-account" {
				return false
			}
		}
		return true
	}
}

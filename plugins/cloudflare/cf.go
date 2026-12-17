package cloudflare

import (
	"slices"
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
		notForOfflineFlags(),
		notForAlternateAuthFlags(),
	)
}

// notForOfflineFlags skips token injection when --dry-run (prints the outgoing request
// or validates the build locally without calling Cloudflare's API) or --local (operates
// on local simulator state only) is passed before "--".
func notForOfflineFlags() sdk.NeedsAuthentication {
	return func(in sdk.NeedsAuthenticationInput) bool {
		for _, arg := range argsBeforeTerminator(in.CommandArgs) {
			if isTruthyBoolFlag(arg, "--dry-run") || isTruthyBoolFlag(arg, "--local") {
				return false
			}
		}
		return true
	}
}

// notForAlternateAuthFlags skips token injection when the user explicitly selects
// an OAuth profile (--profile) or throwaway account (--temporary-account) before "--",
// because CLOUDFLARE_API_TOKEN takes higher precedence than --profile in cf.
func notForAlternateAuthFlags() sdk.NeedsAuthentication {
	return func(in sdk.NeedsAuthenticationInput) bool {
		for _, arg := range argsBeforeTerminator(in.CommandArgs) {
			if arg == "--profile" || strings.HasPrefix(arg, "--profile=") || isTruthyBoolFlag(arg, "--temporary-account") {
				return false
			}
		}
		return true
	}
}

func argsBeforeTerminator(args []string) []string {
	if i := slices.Index(args, "--"); i >= 0 {
		return args[:i]
	}
	return args
}

func isTruthyBoolFlag(arg, flag string) bool {
	return arg == flag || arg == flag+"=true"
}

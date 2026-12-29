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
		needsauth.NotForVersion(),
		notForHelp(),
		needsauth.NotWithoutArgs(),
		needsauth.NotForCommand("cli"),
		needsauth.NotForCommand("schema"),
		needsauth.NotForCommand("docs"),
		needsauth.NotForCommand("complete"),
		needsauth.NotForCommand("self-update"),
		needsauth.NotForCommand("init"),
		needsauth.NotForCommand("build"),
		needsauth.NotForCommand("migrate"),
		notForAuthProfileCommands(),
		notForOfflineFlags(),
		notForAlternateAuthFlags(),
	)
}

// notForOfflineFlags skips token injection when --dry-run (prints the outgoing request
// or validates the build locally without calling Cloudflare's API) or --local (operates
// on local simulator state only) is passed before "--".
func notForOfflineFlags() sdk.NeedsAuthentication {
	return func(in sdk.NeedsAuthenticationInput) bool {
		args := argsBeforeTerminator(in.CommandArgs)
		return !boolFlagEnabled(args, "--dry-run") && !boolFlagEnabled(args, "--local")
	}
}

// notForAlternateAuthFlags skips token injection when the user explicitly selects
// an OAuth profile (--profile) or throwaway account (--temporary-account) before "--",
// because CLOUDFLARE_API_TOKEN takes higher precedence than --profile in cf.
func notForAlternateAuthFlags() sdk.NeedsAuthentication {
	return func(in sdk.NeedsAuthenticationInput) bool {
		args := argsBeforeTerminator(in.CommandArgs)
		if boolFlagEnabled(args, "--temporary-account") {
			return false
		}
		for _, arg := range args {
			if arg == "--profile" || strings.HasPrefix(arg, "--profile=") {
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

// boolFlagEnabled reports whether a boolean flag ends up true. cf parses flags with yargs,
// which accepts "--flag", "--flag=true|false", "--flag true|false" and "--no-flag", and the
// last occurrence wins. Getting this wrong matters: if the token is skipped for a command
// that still calls the API, cf silently falls back to the saved OAuth profile.
func boolFlagEnabled(args []string, flag string) bool {
	enabled := false
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case flag:
			enabled = true
			if i+1 < len(args) && (args[i+1] == "true" || args[i+1] == "false") {
				enabled = args[i+1] == "true"
				i++
			}
		case flag + "=true":
			enabled = true
		case flag + "=false", "--no-" + strings.TrimPrefix(flag, "--"):
			enabled = false
		}
	}
	return enabled
}

// notForHelp skips token injection for help output. needsauth.NotForHelp also matches a bare
// "help" anywhere, so `cf d1 create --name help` would run without the token and fall back to
// the saved OAuth profile. Here "help" only counts as the first argument.
func notForHelp() sdk.NeedsAuthentication {
	return func(in sdk.NeedsAuthenticationInput) bool {
		args := argsBeforeTerminator(in.CommandArgs)
		if len(args) > 0 && args[0] == "help" {
			return false
		}
		return !slices.Contains(args, "--help") && !slices.Contains(args, "-h")
	}
}

// notForAuthProfileCommands skips token injection for `cf auth` profile management, which cf
// refuses to run while CLOUDFLARE_API_TOKEN is set. Global flags can come before "auth"
// (for example `cf -q auth activate work`), so the command is matched on positional arguments.
func notForAuthProfileCommands() sdk.NeedsAuthentication {
	skip := []string{"login", "logout", "create", "list", "activate", "deactivate", "delete"}
	return func(in sdk.NeedsAuthenticationInput) bool {
		positional := positionalArgs(argsBeforeTerminator(in.CommandArgs))
		if len(positional) == 0 || positional[0] != "auth" {
			return true
		}
		return len(positional) > 1 && !slices.Contains(skip, positional[1])
	}
}

// globalFlagsWithValue are cf's global flags whose value can be a separate argument.
var globalFlagsWithValue = []string{"-z", "--zone", "-m", "--mode", "--profile", "--persist-to"}

// positionalArgs drops flags, and the values of cf's global value flags, from args.
func positionalArgs(args []string) []string {
	var positional []string
	for i := 0; i < len(args); i++ {
		if slices.Contains(globalFlagsWithValue, args[i]) {
			i++
			continue
		}
		if !strings.HasPrefix(args[i], "-") {
			positional = append(positional, args[i])
		}
	}
	return positional
}

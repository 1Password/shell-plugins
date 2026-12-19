package sqitch

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func Sqitch() schema.Executable {
	return schema.Executable{
		Name:    "Sqitch",
		Runs:    []string{"sqitch"},
		DocsURL: sdk.URL("https://sqitch.org/docs/"),
		NeedsAuth: needsauth.IfAll(
			needsDatabase,
			needsauth.NotWhenContainsArgs("--man"),
			// Sqitch uses -h for the database host.
			needsauth.NotWhenContainsArgs("--help"),
			needsauth.NotWhenContainsArgs("--version"),
			needsauth.NotWhenContainsArgs("--etc-path"),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.DatabaseCredentials,
			},
		},
	}
}

// Leave checkout out because Git and its hooks could inherit database credentials.
// Skip known global options without treating their values as commands.
func needsDatabase(in sdk.NeedsAuthenticationInput) bool {
	args := in.CommandArgs
	for len(args) > 0 {
		switch args[0] {
		case "--no-pager", "--quiet", "--verbose", "-V", "-v":
			args = args[1:]
		case "--chdir", "--cd", "-C":
			if len(args) < 2 {
				return false
			}
			args = args[2:]
		case "deploy", "log", "revert", "status", "upgrade", "verify", "rebase":
			return true
		default:
			return false
		}
	}
	return false
}

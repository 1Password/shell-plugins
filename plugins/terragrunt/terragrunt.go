package terragrunt

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
)

func TerragruntCLI() schema.Executable {
	return schema.Executable{
		Name:    "Terragrunt CLI",
		Runs:    []string{"terragrunt"},
		DocsURL: sdk.URL("https://terragrunt.gruntwork.io/docs/reference/cli-options/"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsProjectCredentials,
		),
		Uses: []schema.CredentialUsage{
			{
				Description: "Credentials to use within the Terragrunt project",
				SelectFrom: &schema.CredentialSelection{
					ID:                    "project",
					IncludeAllCredentials: true,
					AllowMultiple:         true,
				},
				Optional: true,
			}}}
}

// Match the command in its expected position so an argument to exec or a
// flag value cannot enable project credentials.
func needsProjectCredentials(in sdk.NeedsAuthenticationInput) bool {
	args := in.CommandArgs
	for len(args) > 0 {
		switch args[0] {
		case "--non-interactive", "--no-color":
			args = args[1:]
		case "--working-dir":
			if len(args) < 2 {
				return false
			}
			args = args[2:]
		default:
			return projectCommand(args)
		}
	}
	return false
}

func projectCommand(args []string) bool {
	switch args[0] {
	case "run":
		args = args[1:]
		if len(args) > 0 && args[0] == "--all" {
			args = args[1:]
		}
		if len(args) > 0 && args[0] == "--" {
			args = args[1:]
		}
	case "run-all":
		args = args[1:]
	case "output-module-groups":
		return true
	}
	if len(args) == 0 {
		return false
	}
	switch args[0] {
	case "init", "refresh", "plan", "apply", "destroy", "import", "test", "output", "validate":
		return true
	case "state":
		return len(args) > 1 && args[1] == "list"
	}
	return false
}

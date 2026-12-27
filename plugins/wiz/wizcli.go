package wiz

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func WizCLI() schema.Executable {
	return schema.Executable{
		Name:    "Wiz CLI",
		Runs:    []string{"wizcli"},
		DocsURL: sdk.URL("https://docs.wiz.io/wiz-docs/docs/wiz-cli-overview"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.IfAny(
				needsauth.ForCommand("scan", "dir"),
				needsauth.ForCommand("scan", "container-image"),
				needsauth.ForCommand("scan", "vm"),
				needsauth.ForCommand("scan", "vm-image"),
				needsauth.ForCommand("tag"),
			),
			withoutAuthFlags,
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.SecretKey,
			},
		},
	}
}

func withoutAuthFlags(in sdk.NeedsAuthenticationInput) bool {
	for _, arg := range in.CommandArgs {
		flag, _, _ := strings.Cut(arg, "=")
		switch flag {
		case "--client-id", "--client-secret", "--use-device-code":
			return false
		}
	}
	return true
}

package aws

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func AWSDynamodbDynein() schema.Executable {
	return schema.Executable{
		Name:    "AWS DynamoDB Dynein",
		Runs:    []string{"dy"},
		DocsURL: sdk.URL("https://github.com/awslabs/dynein"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			needsauth.NotWithoutArgs(),
			needsauth.NotForCommand("config"),
			needsauth.NotForExactArgs("--third-party-attribution"),
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.AccessKey,
			},
		},
	}
}

package wiz

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

const clientID sdk.FieldName = "Client ID"

func SecretKey() schema.CredentialType {
	mapping := map[string]sdk.FieldName{"WIZ_CLIENT_ID": clientID, "WIZ_CLIENT_SECRET": fieldname.ClientSecret}
	return schema.CredentialType{
		Name:          credname.SecretKey,
		DocsURL:       sdk.URL("https://docs.wiz.io/wiz-docs/docs/set-up-wiz-cli"),
		ManagementURL: sdk.URL("https://app.wiz.io/settings/service-accounts"),
		Fields: []schema.CredentialField{
			{Name: clientID, MarkdownDescription: "Client ID of the Wiz service account."},
			{Name: fieldname.ClientSecret, Secret: true, MarkdownDescription: "Client secret of the Wiz service account."},
		},
		DefaultProvisioner: provision.EnvVars(mapping),
		Importer:           importer.TryEnvVarPair(mapping),
	}
}

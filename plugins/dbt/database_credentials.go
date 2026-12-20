package dbt

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func DatabaseCredentials() schema.CredentialType {
	return schema.CredentialType{
		Name:    credname.DatabaseCredentials,
		DocsURL: sdk.URL("https://docs.getdbt.com/reference/dbt-jinja-functions/env_var"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Host,
				MarkdownDescription: "Database host (DBT_HOST).",
				Optional:            true,
			},
			{
				Name:                fieldname.Port,
				MarkdownDescription: "Database port (DBT_PORT). Convert it to a number in profiles.yml.",
				Optional:            true,
			},
			{
				Name:                fieldname.User,
				MarkdownDescription: "Database user (DBT_USER).",
				Optional:            true,
			},
			{
				Name:                fieldname.Password,
				MarkdownDescription: "Database password. Reference it in profiles.yml with {{ env_var('DBT_ENV_SECRET_PASSWORD') }}.",
				Secret:              true,
			},
			{
				Name:                fieldname.Database,
				MarkdownDescription: "Database name (DBT_DB).",
				Optional:            true,
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer:           importer.TryEnvVarPair(defaultEnvVarMapping),
	}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"DBT_HOST":                fieldname.Host,
	"DBT_PORT":                fieldname.Port,
	"DBT_USER":                fieldname.User,
	"DBT_ENV_SECRET_PASSWORD": fieldname.Password,
	"DBT_DB":                  fieldname.Database,
}

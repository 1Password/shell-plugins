package influxdb

import (
	"context"
	"os"
	"sort"
	"strings"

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
		DocsURL: sdk.URL("https://docs.influxdata.com/influxdb/cloud/reference/cli/influx/config/"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Host,
				MarkdownDescription: "InfluxDB host name",
			},
			{
				Name:                fieldname.Organization,
				MarkdownDescription: "InfluxDB Organization name",
			},
			{
				Name:                fieldname.AccessToken,
				MarkdownDescription: "InfluxDB Token value",
				Secret:              true,
			},
		},
		DefaultProvisioner: provision.EnvVars(defaultEnvVarMapping),
		Importer: importer.TryAll(
			importer.TryEnvVarPair(defaultEnvVarMapping),
			TryInfluxDBConfigFile(),
		),
	}
}

var defaultEnvVarMapping = map[string]sdk.FieldName{
	"INFLUX_HOST":  fieldname.Host,
	"INFLUX_ORG":   fieldname.Organization,
	"INFLUX_TOKEN": fieldname.AccessToken,
}

// configsPath returns the path of the file influx stores its connection configs in.
func configsPath() string {
	path := os.Getenv("INFLUX_CONFIGS_PATH")
	if path == "" {
		return "~/.influxdbv2/configs"
	}

	// influx doesn't expand ~ in this variable, but importer.TryFile does.
	if strings.HasPrefix(path, "~/") {
		return "./" + path
	}
	return path
}

func TryInfluxDBConfigFile() sdk.Importer {
	return importer.TryFile(configsPath(), func(ctx context.Context, contents importer.FileContents, in sdk.ImportInput, out *sdk.ImportAttempt) {
		var configs map[string]Config
		if err := contents.ToTOML(&configs); err != nil {
			out.AddError(err)
			return
		}

		names := make([]string, 0, len(configs))
		for name := range configs {
			names = append(names, name)
		}
		sort.Strings(names)

		for _, name := range names {
			config := configs[name]
			// Configs created with a username and password have no token.
			if config.Token == "" {
				continue
			}

			fields := map[sdk.FieldName]string{
				fieldname.AccessToken: config.Token,
			}
			if config.Host != "" {
				fields[fieldname.Host] = config.Host
			}
			if config.Organization != "" {
				fields[fieldname.Organization] = config.Organization
			}

			out.AddCandidate(sdk.ImportCandidate{
				NameHint: importer.SanitizeNameHint(name),
				Fields:   fields,
			})
		}
	})
}

type Config struct {
	Host         string `toml:"url"`
	Organization string `toml:"org"`
	Token        string `toml:"token"`
}

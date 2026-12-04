package poetry

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema"
)

func New() schema.Plugin {
	return schema.Plugin{
		Name: "poetry",
		Platform: schema.PlatformInfo{
			Name:     "Poetry",
			Homepage: sdk.URL("https://python-poetry.org"),
		},
		Credentials: []schema.CredentialType{
			APIToken(),
		},
		Executables: []schema.Executable{
			PoetryCLI(),
		},
	}
}

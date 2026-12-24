package laravelcloud

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema"
)

func New() schema.Plugin {
	return schema.Plugin{
		Name: "laravelcloud",
		Platform: schema.PlatformInfo{
			Name:     "Laravel Cloud",
			Homepage: sdk.URL("https://cloud.laravel.com"),
		},
		Credentials: []schema.CredentialType{
			APIToken(),
		},
		Executables: []schema.Executable{
			LaravelCloudCLI(),
		},
	}
}

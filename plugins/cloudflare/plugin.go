package cloudflare

import (
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema"
)

func New() schema.Plugin {
	return schema.Plugin{
		Name: "cloudflare",
		Platform: schema.PlatformInfo{
			Name:     "Cloudflare",
			Homepage: sdk.URL("https://www.cloudflare.com"),
		},
		Credentials: []schema.CredentialType{
			APIToken(),
		},
		Executables: []schema.Executable{
			CFCLI(),
			CloudflareAliasCLI(),
		},
	}
}

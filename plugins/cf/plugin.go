package cf

import (
	"github.com/1Password/shell-plugins/plugins/wrangler"
	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema"
)

func New() schema.Plugin {
	return schema.Plugin{
		Name: "cf",
		Platform: schema.PlatformInfo{
			Name:     "Cloudflare",
			Homepage: sdk.URL("https://developers.cloudflare.com/cf/"),
		},
		Credentials: []schema.CredentialType{
			// cf reads the same CLOUDFLARE_API_TOKEN and CLOUDFLARE_ACCOUNT_ID variables as Wrangler,
			// so it shares Wrangler's API token credential and the same 1Password item works for both.
			wrangler.APIToken(),
		},
		Executables: []schema.Executable{
			CloudflareCLI(),
		},
	}
}

package digitalocean

import (
	"context"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

// doctl only reads DIGITALOCEAN_ACCESS_TOKEN for its "default" context; for a named context it
// reads the token from auth-contexts in config.yaml. Pin the default context so that the
// provisioned token is used whichever context is active in the config file.
type doctlProvisioner struct {
	sdk.Provisioner
}

func DoctlProvisioner() sdk.Provisioner {
	return doctlProvisioner{
		Provisioner: provision.EnvVars(map[string]sdk.FieldName{
			"DIGITALOCEAN_ACCESS_TOKEN": fieldname.Token,
		}),
	}
}

func (p doctlProvisioner) Provision(ctx context.Context, in sdk.ProvisionInput, out *sdk.ProvisionOutput) {
	p.Provisioner.Provision(ctx, in, out)
	out.AddEnvVar("DIGITALOCEAN_CONTEXT", "default")
}

func (p doctlProvisioner) Description() string {
	return "Provision environment variables: DIGITALOCEAN_ACCESS_TOKEN, DIGITALOCEAN_CONTEXT"
}

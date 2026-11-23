package poetry

import (
	"context"
	"fmt"
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

// poetryTokenEnvVarPrefix is the prefix of the environment variable that the poetry CLI uses to
// provision the API token for a package repository, e.g. "pypi" or "testpypi".
const poetryTokenEnvVarPrefix = "POETRY_PYPI_TOKEN_"

// PoetryRepositoryNames contains the package repository names that the poetry CLI is provisioned
// for out of the box, e.g. the default PyPI instance and the PyPI test instance.
var PoetryRepositoryNames = []string{"pypi", "testpypi"}

// poetryTokenEnvVar returns the name of the environment variable that the poetry CLI uses to
// provision the API token for the package repository with the given name, e.g. "pypi" or "testpypi".
func poetryTokenEnvVar(repositoryName string) string {
	return fmt.Sprintf("%s%s", poetryTokenEnvVarPrefix, strings.ToUpper(repositoryName))
}

type poetryProvisioner struct{}

// PoetryProvisioner provisions the API token for the supported package repositories via the
// environment variables that the poetry CLI understands.
func PoetryProvisioner() sdk.Provisioner {
	return poetryProvisioner{}
}

func (p poetryProvisioner) Description() string {
	return "Provision Poetry API token via POETRY_PYPI_TOKEN_* environment variables"
}

func (p poetryProvisioner) Provision(ctx context.Context, in sdk.ProvisionInput, out *sdk.ProvisionOutput) {
	token := in.ItemFields[fieldname.Token]
	for _, repositoryName := range PoetryRepositoryNames {
		out.AddEnvVar(poetryTokenEnvVar(repositoryName), token)
	}
}

func (p poetryProvisioner) Deprovision(ctx context.Context, in sdk.DeprovisionInput, out *sdk.DeprovisionOutput) {
	// Environment variables are automatically cleaned up when the process ends.
}

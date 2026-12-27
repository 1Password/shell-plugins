package terragrunt

import (
	"strings"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
)

func TestProjectCredentials(t *testing.T) {
	e := TerragruntCLI()
	for command, want := range map[string]bool{
		"plan": true, "run -- plan": true, "run --all -- plan": true, "run --all plan": true,
		"--non-interactive plan": true, "--working-dir dir plan": true, "output": true,
		"run-all apply": true, "state list": true, "run -- state list": true,
		"": false, "help": false, "plan --help": false, "--version": false, "run -- version": false,
		"exec -- plan": false, "--working-dir plan": false, "run --filter plan": false, "run": false,
	} {
		t.Run(command, func(t *testing.T) {
			in := sdk.NeedsAuthenticationInput{CommandArgs: strings.Fields(command)}
			got := e.NeedsAuth(in)
			if got != want {
				t.Errorf("executable needs auth = %v, want %v", got, want)
			}
			if usage := e.Uses[0].NeedsAuth; got && usage != nil && !usage(in) {
				t.Error("credential usage rejected command")
			}
		})
	}
}

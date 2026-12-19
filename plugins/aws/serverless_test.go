package aws

import (
	"strings"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
)

func TestServerlessNeedsAuth(t *testing.T) {
	for command, want := range map[string]bool{
		"": false, "--help": false, "--version": false, "deploy --help": false,
		"login": false, "logout": false, "deploy": true, "deploy function": true, "info": true,
	} {
		t.Run(command, func(t *testing.T) {
			got := ServerlessCLI().NeedsAuth(sdk.NeedsAuthenticationInput{CommandArgs: strings.Fields(command)})
			if got != want {
				t.Errorf("NeedsAuth = %v, want %v", got, want)
			}
		})
	}
}

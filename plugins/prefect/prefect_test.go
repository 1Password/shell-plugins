package prefect

import (
	"strings"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
)

func TestPrefectNeedsAuth(t *testing.T) {
	for command, want := range map[string]bool{
		"":                                       false,
		"flow ls":                                true,
		"cloud workspace ls":                     true,
		"flow --help":                            false,
		"version":                                false,
		"config view --show-secrets":             false,
		"--no-prompt config view --show-secrets": false,
		"cloud login":                            false,
		"cloud logout":                           false,
		"profile inspect":                        false,
		"profiles ls":                            false,
		"--profile staging flow ls":              false,
		"flow ls --profile=staging":              false,
	} {
		t.Run(command, func(t *testing.T) {
			if got := PrefectCLI().NeedsAuth(sdk.NeedsAuthenticationInput{CommandArgs: strings.Fields(command)}); got != want {
				t.Errorf("NeedsAuth = %v, want %v", got, want)
			}
		})
	}
}

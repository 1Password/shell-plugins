package sqitch

import (
	"strings"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
)

func TestSqitchNeedsAuth(t *testing.T) {
	for command, want := range map[string]bool{
		"status -h localhost": true,
		"status --version":    false,
		"status --etc-path":   false,
		"status":              true,
		"--no-pager status":   true,
		"--chdir . status":    true,
		"--quiet deploy":      true,
		"verify":              true,
		"log":                 true,
		"upgrade":             true,
		"revert":              true,
		"rebase":              true,
		"checkout main":       false,
		"":                    false,
		"config status":       false,
		"plan":                false,
		"--chdir status plan": false,
		"status --help":       false,
		"status --man":        false,
		"--version":           false,
		"init":                false,
	} {
		t.Run(command, func(t *testing.T) {
			got := Sqitch().NeedsAuth(sdk.NeedsAuthenticationInput{CommandArgs: strings.Fields(command)})
			if got != want {
				t.Errorf("NeedsAuth = %v, want %v", got, want)
			}
		})
	}
}

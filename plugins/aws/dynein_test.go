package aws

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestDyneinNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, AWSDynamodbDynein().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"bare":               {},
		"help":               {Args: []string{"help", "list"}},
		"version":            {Args: []string{"--version"}},
		"dump config":        {Args: []string{"config", "dump"}},
		"clear config":       {Args: []string{"config", "clear"}},
		"attribution":        {Args: []string{"--third-party-attribution"}},
		"list":               {Args: []string{"ls"}, ExpectedNeedsAuth: true},
		"shell":              {Args: []string{"--shell"}, ExpectedNeedsAuth: true},
		"table named config": {Args: []string{"--table", "config", "scan"}, ExpectedNeedsAuth: true},
	})
}

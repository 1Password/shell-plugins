package shodan

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestShodanNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, ShodanCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"bare":          {},
		"help":          {Args: []string{"info", "--help"}},
		"version":       {Args: []string{"version"}},
		"init":          {Args: []string{"init"}},
		"init with key": {Args: []string{"init", "EXAMPLE"}},
		"parse":         {Args: []string{"parse", "results.json.gz"}},
		"convert":       {Args: []string{"convert", "results.json.gz", "csv"}},
		"info":          {Args: []string{"info"}, ExpectedNeedsAuth: true},
		"search term":   {Args: []string{"search", "init"}, ExpectedNeedsAuth: true},
	})
}

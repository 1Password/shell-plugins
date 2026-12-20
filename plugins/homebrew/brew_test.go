package homebrew

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestHomebrewNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, HomebrewCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"local audit":        {Args: []string{"audit", "wget"}},
		"strict audit":       {Args: []string{"audit", "--strict", "wget"}},
		"tap only":           {Args: []string{"audit", "--tap=example/tools"}},
		"online":             {Args: []string{"audit", "--online", "--cask", "example"}, ExpectedNeedsAuth: true},
		"online after name":  {Args: []string{"audit", "wget", "--online"}, ExpectedNeedsAuth: true},
		"new implies online": {Args: []string{"audit", "--new", "wget"}, ExpectedNeedsAuth: true},
		"help":               {Args: []string{"audit", "--online", "--help"}},
		"end of options":     {Args: []string{"audit", "--", "--online"}},
		"other command":      {Args: []string{"list", "--online"}},
		"existing install":   {Args: []string{"install", "wget"}, ExpectedNeedsAuth: true},
	})
}

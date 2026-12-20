package qodana

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestQodanaNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, QodanaCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"no command":         {},
		"help":               {Args: []string{"scan", "--help"}},
		"version":            {Args: []string{"--version"}},
		"init":               {Args: []string{"init"}, ExpectedNeedsAuth: true},
		"scan":               {Args: []string{"scan"}, ExpectedNeedsAuth: true},
		"send":               {Args: []string{"send"}, ExpectedNeedsAuth: true},
		"project named view": {Args: []string{"scan", "--project-dir", "view"}, ExpectedNeedsAuth: true},
		"results named show": {Args: []string{"send", "--results-dir", "show"}, ExpectedNeedsAuth: true},
		"global flags":       {Args: []string{"--log-level", "info", "scan"}, ExpectedNeedsAuth: true},
		"global flag only":   {Args: []string{"--disable-update-checks"}},
		"cloc":               {Args: []string{"cloc"}},
		"completion":         {Args: []string{"completion", "bash"}},
		"contributors":       {Args: []string{"contributors"}},
		"pull":               {Args: []string{"pull"}},
		"show":               {Args: []string{"show"}},
		"view":               {Args: []string{"view"}},
	})
}

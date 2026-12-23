package cf

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestCloudflareCLINeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, CloudflareCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"yes for zones list": {
			Args:              []string{"zones", "list"},
			ExpectedNeedsAuth: true,
		},
		"yes for deploy": {
			Args:              []string{"deploy"},
			ExpectedNeedsAuth: true,
		},
		"yes for auth whoami": {
			Args:              []string{"auth", "whoami"},
			ExpectedNeedsAuth: true,
		},
		"yes when a local command name is only an argument value": {
			Args:              []string{"accounts", "list", "--name", "docs"},
			ExpectedNeedsAuth: true,
		},
		"no without args": {
			Args:              []string{},
			ExpectedNeedsAuth: false,
		},
		"no for version": {
			Args:              []string{"--version"},
			ExpectedNeedsAuth: false,
		},
		"no for help": {
			Args:              []string{"dns", "records", "list", "--help"},
			ExpectedNeedsAuth: false,
		},
		"no for command search": {
			Args:              []string{"cli", "search", "create a DNS record"},
			ExpectedNeedsAuth: false,
		},
		"no for docs search": {
			Args:              []string{"docs", "search", "proxy a DNS record"},
			ExpectedNeedsAuth: false,
		},
		"no for schema": {
			Args:              []string{"schema", "d1", "create"},
			ExpectedNeedsAuth: false,
		},
		"no for shell completion": {
			Args:              []string{"complete", "zsh"},
			ExpectedNeedsAuth: false,
		},
		"no for dry run": {
			Args:              []string{"d1", "create", "--name", "my-database", "--dry-run"},
			ExpectedNeedsAuth: false,
		},
		"no for local data": {
			Args:              []string{"kv", "keys", "list", "--local"},
			ExpectedNeedsAuth: false,
		},
	})
}

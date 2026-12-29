package cloudflare

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestCFCLINeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, CFCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		// Positive cases: commands that may hit Cloudflare API
		"deploy": {
			Args:              []string{"deploy"},
			ExpectedNeedsAuth: true,
		},
		"deploy prebuilt": {
			Args:              []string{"deploy", "--prebuilt"},
			ExpectedNeedsAuth: true,
		},
		"dev": {
			Args:              []string{"dev"},
			ExpectedNeedsAuth: true,
		},
		"dev with mode": {
			Args:              []string{"dev", "--mode", "staging"},
			ExpectedNeedsAuth: true,
		},
		"zones list": {
			Args:              []string{"zones", "list"},
			ExpectedNeedsAuth: true,
		},
		"d1 database list": {
			Args:              []string{"d1", "database", "list"},
			ExpectedNeedsAuth: true,
		},
		"auth whoami": {
			Args:              []string{"auth", "whoami"},
			ExpectedNeedsAuth: true,
		},
		"auth whoami json": {
			Args:              []string{"auth", "whoami", "--json"},
			ExpectedNeedsAuth: true,
		},
		"auth scopes": {
			Args:              []string{"auth", "scopes"},
			ExpectedNeedsAuth: true,
		},
		"offline command name as flag value": {
			Args:              []string{"accounts", "list", "--name", "docs"},
			ExpectedNeedsAuth: true,
		},
		"dry-run flag explicitly false": {
			Args:              []string{"deploy", "--dry-run=false"},
			ExpectedNeedsAuth: true,
		},
		"local flag explicitly false": {
			Args:              []string{"kv", "keys", "list", "--local=false"},
			ExpectedNeedsAuth: true,
		},
		"help as a flag value": {
			Args:              []string{"d1", "create", "--name", "help"},
			ExpectedNeedsAuth: true,
		},
		"help as a positional value": {
			Args:              []string{"kv", "keys", "put", "help", "value"},
			ExpectedNeedsAuth: true,
		},
		"dry-run flag false as separate value": {
			Args:              []string{"d1", "create", "--name", "x", "--dry-run", "false"},
			ExpectedNeedsAuth: true,
		},
		"local flag false as separate value": {
			Args:              []string{"d1", "create", "--name", "x", "--local", "false"},
			ExpectedNeedsAuth: true,
		},
		"dry-run flag negated later": {
			Args:              []string{"d1", "create", "--name", "x", "--dry-run", "--no-dry-run"},
			ExpectedNeedsAuth: true,
		},
		"temporary account flag false": {
			Args:              []string{"deploy", "--temporary-account", "false"},
			ExpectedNeedsAuth: true,
		},
		"zone flag value named auth": {
			Args:              []string{"--zone", "auth", "zones", "list"},
			ExpectedNeedsAuth: true,
		},
		"dry-run flag after double dash": {
			Args:              []string{"deploy", "--", "--dry-run"},
			ExpectedNeedsAuth: true,
		},
		"local flag after double dash": {
			Args:              []string{"dev", "--", "--local"},
			ExpectedNeedsAuth: true,
		},
		"profile flag after double dash": {
			Args:              []string{"deploy", "--", "--profile", "not-a-cf-flag"},
			ExpectedNeedsAuth: true,
		},

		// Negative cases: help, version, empty args, offline commands/flags, profile management, alternate auth flags
		"no args": {
			Args:              []string{},
			ExpectedNeedsAuth: false,
		},
		"help flag": {
			Args:              []string{"--help"},
			ExpectedNeedsAuth: false,
		},
		"short help flag": {
			Args:              []string{"-h"},
			ExpectedNeedsAuth: false,
		},
		"help subcommand": {
			Args:              []string{"help"},
			ExpectedNeedsAuth: false,
		},
		"subcommand help": {
			Args:              []string{"zones", "--help"},
			ExpectedNeedsAuth: false,
		},
		"version flag": {
			Args:              []string{"--version"},
			ExpectedNeedsAuth: false,
		},
		"short version flag": {
			Args:              []string{"-v"},
			ExpectedNeedsAuth: false,
		},
		"uppercase short version flag": {
			Args:              []string{"-V"},
			ExpectedNeedsAuth: false,
		},
		"version subcommand": {
			Args:              []string{"version"},
			ExpectedNeedsAuth: false,
		},
		"cli search": {
			Args:              []string{"cli", "search", "create dns record"},
			ExpectedNeedsAuth: false,
		},
		"schema": {
			Args:              []string{"schema", "zones", "list"},
			ExpectedNeedsAuth: false,
		},
		"docs search": {
			Args:              []string{"docs", "search", "workers"},
			ExpectedNeedsAuth: false,
		},
		"complete": {
			Args:              []string{"complete", "zsh", "--install"},
			ExpectedNeedsAuth: false,
		},
		"self-update": {
			Args:              []string{"self-update"},
			ExpectedNeedsAuth: false,
		},
		"init": {
			Args:              []string{"init"},
			ExpectedNeedsAuth: false,
		},
		"build": {
			Args:              []string{"build"},
			ExpectedNeedsAuth: false,
		},
		"migrate": {
			Args:              []string{"migrate"},
			ExpectedNeedsAuth: false,
		},
		"api resource dry-run": {
			Args:              []string{"d1", "create", "--name", "my-database", "--dry-run"},
			ExpectedNeedsAuth: false,
		},
		"deploy dry-run": {
			Args:              []string{"deploy", "--dry-run"},
			ExpectedNeedsAuth: false,
		},
		"dry-run equals true": {
			Args:              []string{"zones", "create", "--name", "example.com", "--dry-run=true"},
			ExpectedNeedsAuth: false,
		},
		"kv local": {
			Args:              []string{"kv", "keys", "list", "--local"},
			ExpectedNeedsAuth: false,
		},
		"d1 migrations local equals true": {
			Args:              []string{"d1", "migrations", "apply", "DB", "--local=true"},
			ExpectedNeedsAuth: false,
		},
		"auth without subcommand": {
			Args:              []string{"auth"},
			ExpectedNeedsAuth: false,
		},
		"auth login": {
			Args:              []string{"auth", "login"},
			ExpectedNeedsAuth: false,
		},
		"auth logout": {
			Args:              []string{"auth", "logout"},
			ExpectedNeedsAuth: false,
		},
		"auth create": {
			Args:              []string{"auth", "create", "work"},
			ExpectedNeedsAuth: false,
		},
		"auth list": {
			Args:              []string{"auth", "list"},
			ExpectedNeedsAuth: false,
		},
		"auth activate": {
			Args:              []string{"auth", "activate", "work"},
			ExpectedNeedsAuth: false,
		},
		"auth deactivate": {
			Args:              []string{"auth", "deactivate"},
			ExpectedNeedsAuth: false,
		},
		"auth delete": {
			Args:              []string{"auth", "delete", "work"},
			ExpectedNeedsAuth: false,
		},
		"auth activate after global flag": {
			Args:              []string{"-q", "auth", "activate", "work"},
			ExpectedNeedsAuth: false,
		},
		"auth login after global value flag": {
			Args:              []string{"--zone", "example.com", "auth", "login"},
			ExpectedNeedsAuth: false,
		},
		"dry-run flag true as separate value": {
			Args:              []string{"d1", "create", "--name", "x", "--dry-run", "true"},
			ExpectedNeedsAuth: false,
		},
		"dry-run re-enabled after negation": {
			Args:              []string{"deploy", "--no-dry-run", "--dry-run"},
			ExpectedNeedsAuth: false,
		},
		"profile flag separated": {
			Args:              []string{"zones", "list", "--profile", "work"},
			ExpectedNeedsAuth: false,
		},
		"profile flag equals": {
			Args:              []string{"--profile=work", "zones", "list"},
			ExpectedNeedsAuth: false,
		},
		"temporary account flag": {
			Args:              []string{"deploy", "--temporary-account"},
			ExpectedNeedsAuth: false,
		},
	})
}

func TestCloudflareExecutables(t *testing.T) {
	plugin := New()
	require.Len(t, plugin.Executables, 2)

	cf := plugin.Executables[0]
	assert.Equal(t, "Cloudflare CLI", cf.Name)
	assert.Equal(t, []string{"cf"}, cf.Runs)

	alias := plugin.Executables[1]
	assert.Equal(t, "Cloudflare CLI (cloudflare)", alias.Name)
	assert.Equal(t, []string{"cloudflare"}, alias.Runs)

	// Verify alias executable shares the same NeedsAuth behavior.
	plugintest.TestNeedsAuth(t, alias.NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"zones list": {
			Args:              []string{"zones", "list"},
			ExpectedNeedsAuth: true,
		},
		"cli search": {
			Args:              []string{"cli", "search", "dns"},
			ExpectedNeedsAuth: false,
		},
		"profile flag": {
			Args:              []string{"--profile=work", "zones", "list"},
			ExpectedNeedsAuth: false,
		},
		"dry-run flag": {
			Args:              []string{"d1", "create", "--name", "db", "--dry-run"},
			ExpectedNeedsAuth: false,
		},
		"local flag": {
			Args:              []string{"kv", "keys", "list", "--local"},
			ExpectedNeedsAuth: false,
		},
	})
}

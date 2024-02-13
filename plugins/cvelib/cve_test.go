package cvelib

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestCVEServicesAPICLINeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, CVEServicesAPICLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"skips auth for -V": {
			Args:              []string{"-V"},
			ExpectedNeedsAuth: false,
		},
		"skips auth for --version": {
			Args:              []string{"--version"},
			ExpectedNeedsAuth: false,
		},
		"skips auth without args": {
			Args:              []string{},
			ExpectedNeedsAuth: false,
		},
		"skips auth for -h": {
			Args:              []string{"user", "-h"},
			ExpectedNeedsAuth: false,
		},
		"skips auth for --help": {
			Args:              []string{"user", "--help"},
			ExpectedNeedsAuth: false,
		},
		"skips auth for ping": {
			Args:              []string{"ping"},
			ExpectedNeedsAuth: false,
		},
		"skips auth for validate": {
			Args:              []string{"validate"},
			ExpectedNeedsAuth: false,
		},
		// All other commands need authentication.  Test with "user"
		// because we used that one for the "-h" and "--help" tests.
		"needs auth for other commands": {
			Args:              []string{"user"},
			ExpectedNeedsAuth: true,
		},
	})
}

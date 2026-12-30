package scorecard

import (
	"testing"

	"github.com/1Password/shell-plugins/sdk/plugintest"
)

func TestNeedsAuth(t *testing.T) {
	plugintest.TestNeedsAuth(t, OpenSSFScorecardCLI().NeedsAuth, map[string]plugintest.NeedsAuthCase{
		"--repo=github.com/ossf/scorecard":            {Args: []string{"--repo=github.com/ossf/scorecard"}, ExpectedNeedsAuth: true},
		"--repo https://github.com/ossf/scorecard":    {Args: []string{"--repo", "https://github.com/ossf/scorecard"}, ExpectedNeedsAuth: true},
		"--repo ossf/scorecard":                       {Args: []string{"--repo", "ossf/scorecard"}, ExpectedNeedsAuth: true},
		"--org=ossf":                                  {Args: []string{"--org=ossf"}, ExpectedNeedsAuth: true},
		"--npm example":                               {Args: []string{"--npm", "example"}, ExpectedNeedsAuth: true},
		"--local=.":                                   {Args: []string{"--local=."}, ExpectedNeedsAuth: false},
		"--local .":                                   {Args: []string{"--local", "."}, ExpectedNeedsAuth: false},
		"--repo gitlab.com/example/project":           {Args: []string{"--repo", "gitlab.com/example/project"}, ExpectedNeedsAuth: false},
		"--repo=https://gitlab.com/example/project":   {Args: []string{"--repo=https://gitlab.com/example/project"}, ExpectedNeedsAuth: false},
		"--repo=https://git.example.org/team/project": {Args: []string{"--repo=https://git.example.org/team/project"}, ExpectedNeedsAuth: false},
		"completion zsh":                              {Args: []string{"completion", "zsh"}, ExpectedNeedsAuth: false},
		"version":                                     {Args: []string{"version"}, ExpectedNeedsAuth: false},
		"--repo=ossf/scorecard --help":                {Args: []string{"--repo=ossf/scorecard", "--help"}, ExpectedNeedsAuth: false},
		"--repo":                                      {Args: []string{"--repo"}, ExpectedNeedsAuth: false},
		"empty":                                       {Args: []string{}, ExpectedNeedsAuth: false},
	})
}

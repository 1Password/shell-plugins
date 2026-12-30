package scorecard

import (
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/needsauth"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
)

func OpenSSFScorecardCLI() schema.Executable {
	return schema.Executable{
		Name:    "OpenSSF Scorecard CLI",
		Runs:    []string{"scorecard"},
		DocsURL: sdk.URL("https://github.com/ossf/scorecard"),
		NeedsAuth: needsauth.IfAll(
			needsauth.NotForHelpOrVersion(),
			githubScan,
		),
		Uses: []schema.CredentialUsage{
			{
				Name: credname.SecretKey,
			},
		},
	}
}

// Only provision the GitHub App for remote scans. Package scans resolve
// their source repository after Scorecard starts.
func githubScan(in sdk.NeedsAuthenticationInput) bool {
	args := in.CommandArgs
	remote := false
	for i, arg := range args {
		flag, value, inline := strings.Cut(arg, "=")
		switch flag {
		case "--local", "completion", "version", "__complete", "__completeNoDesc":
			return false
		case "--repo", "--org", "--npm", "--pypi", "--rubygems", "--nuget":
			if !inline && i+1 < len(args) {
				value = args[i+1]
			}
			if value == "" || strings.HasPrefix(value, "-") {
				return false
			}
			if flag == "--repo" || flag == "--org" {
				target := strings.TrimPrefix(strings.TrimPrefix(value, "https://"), "http://")
				host, _, _ := strings.Cut(target, "/")
				// Accept GitHub URLs and shorthand owner/repo or organization names.
				if !strings.EqualFold(host, "github.com") && (strings.Contains(host, ".") || strings.Contains(value, "://") || strings.Count(target, "/") > 1) {
					return false
				}
			}
			remote = true
		}
	}
	return remote
}

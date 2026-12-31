package scorecard

import (
	"context"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func SecretKey() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.SecretKey,
		DocsURL:       sdk.URL("https://github.com/ossf/scorecard?tab=readme-ov-file#authentication"),
		ManagementURL: sdk.URL("https://github.com/settings/installations"),
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Key,
				MarkdownDescription: "RSA private key used to authenticate GitHub App for OpenSSF Scorecard. This should be a PEM-formatted private key.",
				Secret:              true,
			},
			{
				Name:                "App ID",
				MarkdownDescription: "GitHub App ID for authentication. This is a numeric ID.",
				Secret:              false,
				Composition: &schema.ValueComposition{
					Charset: schema.Charset{
						Digits: true,
					},
				},
			},
			{
				Name:                "Installation ID",
				MarkdownDescription: "GitHub App Installation ID for the target repository or organization. This is a numeric ID and is required.",
				Secret:              false,
				Composition: &schema.ValueComposition{
					Charset: schema.Charset{
						Digits: true,
					},
				},
			},
		},
		DefaultProvisioner: scorecardProvisioner{},
		Importer:           importGitHubApp,
	}
}

// Scorecard reads the key from a file. Store the PEM so it can be
// provisioned even after the original file is removed.
func importGitHubApp(ctx context.Context, in sdk.ImportInput, out *sdk.ImportOutput) {
	path := os.Getenv("GITHUB_APP_KEY_PATH")
	appID := os.Getenv("GITHUB_APP_ID")
	installationID := os.Getenv("GITHUB_APP_INSTALLATION_ID")
	if path == "" || appID == "" || installationID == "" {
		return
	}

	importer.TryFile(path, func(_ context.Context, contents importer.FileContents, _ sdk.ImportInput, attempt *sdk.ImportAttempt) {
		if !isRSAKey(contents) {
			return
		}
		attempt.AddCandidate(sdk.ImportCandidate{Fields: map[sdk.FieldName]string{
			fieldname.Key:     contents.ToString(),
			"App ID":          appID,
			"Installation ID": installationID,
		}})
	})(ctx, in, out)
}

func isRSAKey(contents []byte) bool {
	block, _ := pem.Decode(contents)
	if block == nil {
		return false
	}
	switch block.Type {
	case "RSA PRIVATE KEY":
		_, err := x509.ParsePKCS1PrivateKey(block.Bytes)
		return err == nil
	case "PRIVATE KEY":
		key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
		_, ok := key.(*rsa.PrivateKey)
		return err == nil && ok
	}
	return false
}

type scorecardProvisioner struct{}

func (p scorecardProvisioner) Provision(ctx context.Context, in sdk.ProvisionInput, out *sdk.ProvisionOutput) {
	// Provision the private key as a file
	if key, ok := in.ItemFields[fieldname.Key]; ok {
		keyPath := in.FromTempDir("github-app-key.pem")
		out.AddSecretFile(keyPath, []byte(key))
		out.AddEnvVar("GITHUB_APP_KEY_PATH", keyPath)
	}

	// Provision App ID and Installation ID as environment variables
	if appID, ok := in.ItemFields["App ID"]; ok && appID != "" {
		out.AddEnvVar("GITHUB_APP_ID", appID)
	}
	if installationID, ok := in.ItemFields["Installation ID"]; ok && installationID != "" {
		out.AddEnvVar("GITHUB_APP_INSTALLATION_ID", installationID)
	}
}

func (p scorecardProvisioner) Deprovision(ctx context.Context, in sdk.DeprovisionInput, out *sdk.DeprovisionOutput) {
	// Files get deleted automatically by 1Password CLI and environment variables get wiped when process exits
}

func (p scorecardProvisioner) Description() string {
	return "Provision GitHub App private key as file and IDs as environment variables for OpenSSF Scorecard"
}

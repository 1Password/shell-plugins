package scorecard

import (
	"context"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"os"
	"path/filepath"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/plugintest"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func generateTestPrivateKey(t *testing.T) string {
	// Generate a test RSA private key
	privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatalf("Failed to generate test private key: %v", err)
	}

	// Encode to PEM format
	privateKeyBytes := x509.MarshalPKCS1PrivateKey(privateKey)
	privateKeyPEM := pem.EncodeToMemory(&pem.Block{
		Type:  "RSA PRIVATE KEY",
		Bytes: privateKeyBytes,
	})

	return string(privateKeyPEM)
}

func TestSecretKeyProvisioner(t *testing.T) {
	testPrivateKey := generateTestPrivateKey(t)

	plugintest.TestProvisioner(t, SecretKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"default": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Key:     testPrivateKey,
				"App ID":          "123456",
				"Installation ID": "7890123",
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"GITHUB_APP_ID":              "123456",
					"GITHUB_APP_INSTALLATION_ID": "7890123",
					"GITHUB_APP_KEY_PATH":        "/tmp/github-app-key.pem",
				},
				Files: map[string]sdk.OutputFile{
					"/tmp/github-app-key.pem": {Contents: []byte(testPrivateKey)},
				},
			},
		},
		"partial fields": {
			ItemFields: map[sdk.FieldName]string{
				fieldname.Key: testPrivateKey,
				"App ID":      "123456",
				// Installation ID is missing to test handling of partial fields
			},
			ExpectedOutput: sdk.ProvisionOutput{
				Environment: map[string]string{
					"GITHUB_APP_ID":       "123456",
					"GITHUB_APP_KEY_PATH": "/tmp/github-app-key.pem",
					// GITHUB_APP_INSTALLATION_ID should not be set when field is missing
				},
				Files: map[string]sdk.OutputFile{
					"/tmp/github-app-key.pem": {Contents: []byte(testPrivateKey)},
				},
			},
		},
	})
}

func TestSecretKeyImporter(t *testing.T) {
	key := generateTestPrivateKey(t)
	block, _ := pem.Decode([]byte(key))
	private, err := x509.ParsePKCS1PrivateKey(block.Bytes)
	if err != nil {
		t.Fatal(err)
	}
	der, err := x509.MarshalPKCS8PrivateKey(private)
	if err != nil {
		t.Fatal(err)
	}
	pkcs8 := string(pem.EncodeToMemory(&pem.Block{Type: "PRIVATE KEY", Bytes: der}))
	env := map[string]string{"GITHUB_APP_KEY_PATH": "/keys/app.pem", "GITHUB_APP_ID": "123456", "GITHUB_APP_INSTALLATION_ID": "7890123"}
	plugintest.TestImporter(t, SecretKey().Importer, map[string]plugintest.ImportCase{
		"PKCS8":                {Environment: env, Files: map[string]string{"/keys/app.pem": pkcs8}, ExpectedCandidates: []sdk.ImportCandidate{{Fields: map[sdk.FieldName]string{fieldname.Key: pkcs8, "App ID": "123456", "Installation ID": "7890123"}}}},
		"missing file":         {Environment: env},
		"invalid key":          {Environment: env, Files: map[string]string{"/keys/app.pem": "not a private key"}},
		"missing installation": {Environment: map[string]string{"GITHUB_APP_KEY_PATH": "/keys/app.pem", "GITHUB_APP_ID": "123456", "GITHUB_APP_INSTALLATION_ID": ""}, Files: map[string]string{"/keys/app.pem": key}},
	})
}

func TestKeyRoundTrip(t *testing.T) {
	key := generateTestPrivateKey(t)
	path := filepath.Join(t.TempDir(), "app.pem")
	if err := os.WriteFile(path, []byte(key), 0600); err != nil {
		t.Fatal(err)
	}
	t.Setenv("GITHUB_APP_KEY_PATH", path)
	t.Setenv("GITHUB_APP_ID", "123456")
	t.Setenv("GITHUB_APP_INSTALLATION_ID", "7890123")
	var imported sdk.ImportOutput
	SecretKey().Importer(context.Background(), sdk.ImportInput{}, &imported)
	candidates := imported.AllCandidates()
	if len(candidates) != 1 {
		t.Fatalf("got %d candidates, want one", len(candidates))
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	plugintest.TestProvisioner(t, SecretKey().DefaultProvisioner, map[string]plugintest.ProvisionCase{
		"original deleted": {ItemFields: candidates[0].Fields, ExpectedOutput: sdk.ProvisionOutput{
			Environment: map[string]string{"GITHUB_APP_ID": "123456", "GITHUB_APP_INSTALLATION_ID": "7890123", "GITHUB_APP_KEY_PATH": "/tmp/github-app-key.pem"},
			Files:       map[string]sdk.OutputFile{"/tmp/github-app-key.pem": {Contents: []byte(key)}},
		}},
	})
}

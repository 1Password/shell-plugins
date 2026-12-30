package ansiblevault

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/importer"
	"github.com/1Password/shell-plugins/sdk/provision"
	"github.com/1Password/shell-plugins/sdk/schema"
	"github.com/1Password/shell-plugins/sdk/schema/credname"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func Password() schema.CredentialType {
	return schema.CredentialType{
		Name:          credname.Credential,
		DocsURL:       sdk.URL("https://docs.ansible.com/ansible/latest/cli/ansible-vault.html"),
		ManagementURL: nil,
		Fields: []schema.CredentialField{
			{
				Name:                fieldname.Password,
				MarkdownDescription: "Password to use when encrypting or decrypting.",
				Secret:              true,
			},
		},
		DefaultProvisioner: provision.TempFile(
			passwordFile,
			provision.Filename(".ansible-vault"),
			provision.SetPathAsEnvVar("ANSIBLE_VAULT_PASSWORD_FILE"),
		),
		Importer: importPasswordFile,
	}
}

func passwordFile(in sdk.ProvisionInput) ([]byte, error) {
	if password, ok := in.ItemFields[fieldname.Password]; ok {
		return []byte(password + "\n"), nil
	}
	return nil, fmt.Errorf("unable to find password field")
}

func importPasswordFile(ctx context.Context, in sdk.ImportInput, out *sdk.ImportOutput) {
	file := os.Getenv("ANSIBLE_VAULT_PASSWORD_FILE")
	if file == "" {
		return
	}
	path := file
	if strings.HasPrefix(file, "~/") {
		path = filepath.Join(in.HomeDir, strings.TrimPrefix(file, "~/"))
	} else if filepath.IsAbs(file) {
		path = filepath.Join(in.RootDir, file)
	}
	// Ansible executes password clients. Never import their source or run them.
	info, err := os.Stat(path)
	if err != nil || !info.Mode().IsRegular() || info.Mode().Perm()&0111 != 0 {
		return
	}
	importer.TryFile(file, func(_ context.Context, contents importer.FileContents, _ sdk.ImportInput, attempt *sdk.ImportAttempt) {
		password := strings.Trim(contents.ToString(), " \t\n\r\v\f")
		if password == "" {
			return
		}
		attempt.AddCandidate(sdk.ImportCandidate{Fields: map[sdk.FieldName]string{fieldname.Password: password}})
	})(ctx, in, out)
}

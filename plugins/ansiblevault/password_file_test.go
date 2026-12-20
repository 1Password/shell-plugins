package ansiblevault

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/1Password/shell-plugins/sdk"
	"github.com/1Password/shell-plugins/sdk/schema/fieldname"
)

func TestPasswordFileSelection(t *testing.T) {
	for _, tc := range []struct {
		name, contents, want string
		mode                 os.FileMode
	}{
		{"script", "#!/bin/sh\necho dummyEXAMPLE\n", "", 0700},
		{"CRLF", "dummyEXAMPLE\r\n", "dummyEXAMPLE", 0600},
		{"empty", "\n", "", 0600},
		{"plain", "dummyEXAMPLE", "dummyEXAMPLE", 0600},
	} {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			path := filepath.Join(dir, "client")
			if err := os.WriteFile(path, []byte(tc.contents), tc.mode); err != nil {
				t.Fatal(err)
			}
			t.Setenv("ANSIBLE_VAULT_PASSWORD_FILE", path)
			imp := Password().Importer
			var out sdk.ImportOutput
			imp(context.Background(), sdk.ImportInput{HomeDir: dir, RootDir: "/"}, &out)
			got := out.AllCandidates()
			if tc.want == "" {
				if len(got) != 0 {
					t.Fatal("unexpected password candidate")
				}
			} else if len(got) != 1 || got[0].Fields[fieldname.Password] != tc.want {
				t.Fatal("incorrect password import")
			}
		})
	}
}

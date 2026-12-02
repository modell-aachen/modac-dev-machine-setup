package scripts

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// fakeGh records its arguments and creates the clone target. Its stdout noise
// must not end up in qlone's stdout, which carries only the repository path.
const fakeGh = `#!/bin/sh
echo "$*" > "$FAKE_GH_LOG"
mkdir -p "$4"
echo "Cloning into '$4'..."
`

func TestQlone(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash not found: %v", err)
	}

	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "gh"), []byte(fakeGh), 0755); err != nil {
		t.Fatalf("writing fake gh: %v", err)
	}
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+"/usr/bin:/bin")

	tests := []struct {
		name       string
		args       []string
		prefixes   string
		reposDir   bool
		existing   bool
		wantErr    bool
		wantStdout string // relative to the repos directory
		wantClone  string // repository gh clones into wantStdout, empty if gh must not run
	}{
		{name: "no argument", reposDir: true, wantErr: true},
		{name: "missing repos directory", args: []string{"dotfiles"}, wantErr: true},
		{name: "clones a missing repository", args: []string{"dotfiles"}, reposDir: true, wantStdout: "dotfiles", wantClone: "dotfiles"},
		{name: "keeps an existing repository", args: []string{"dotfiles"}, reposDir: true, existing: true, wantStdout: "dotfiles"},
		{name: "maps a prefix to a subdirectory", args: []string{"ov-im-backend"}, prefixes: "ov-im-=issue-management", reposDir: true, wantStdout: "issue-management/backend", wantClone: "ov-im-backend"},
		{name: "keeps an existing repository in a subdirectory", args: []string{"ov-im-backend"}, prefixes: "ov-im-=issue-management", reposDir: true, existing: true, wantStdout: "issue-management/backend"},
		{name: "ignores prefixes that do not match", args: []string{"dotfiles"}, prefixes: "ov-im-=issue-management", reposDir: true, wantStdout: "dotfiles", wantClone: "dotfiles"},
		{name: "prefers the longest prefix", args: []string{"ov-im-backend"}, prefixes: "ov-=orgavision ov-im-=issue-management", reposDir: true, wantStdout: "issue-management/backend", wantClone: "ov-im-backend"},
		{name: "needs a name after the prefix", args: []string{"ov-im-"}, prefixes: "ov-im-=issue-management", reposDir: true, wantStdout: "ov-im-", wantClone: "ov-im-"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reposDir := filepath.Join(t.TempDir(), "qwiki-repos")
			if tt.reposDir {
				if err := os.MkdirAll(reposDir, 0755); err != nil {
					t.Fatalf("creating repos directory: %v", err)
				}
			}
			if tt.existing {
				if err := os.MkdirAll(filepath.Join(reposDir, tt.wantStdout), 0755); err != nil {
					t.Fatalf("creating existing repository: %v", err)
				}
			}
			ghLog := filepath.Join(t.TempDir(), "gh.log")
			t.Setenv("REPOS_DIRECTORY", reposDir)
			t.Setenv("FAKE_GH_LOG", ghLog)
			t.Setenv("QLONE_PREFIXES", tt.prefixes)

			stdout, err := exec.Command(bash, append([]string{filepath.Join("bash", "qlone")}, tt.args...)...).Output()

			if (err != nil) != tt.wantErr {
				t.Fatalf("qlone error = %v, want error %v", err, tt.wantErr)
			}
			wantStdout := ""
			if tt.wantStdout != "" {
				wantStdout = filepath.Join(reposDir, tt.wantStdout) + "\n"
			}
			if string(stdout) != wantStdout {
				t.Errorf("stdout = %q, want %q", stdout, wantStdout)
			}
			ghArgs, _ := os.ReadFile(ghLog)
			wantGh := ""
			if tt.wantClone != "" {
				wantGh = "repo clone modell-aachen/" + tt.wantClone + " " + filepath.Join(reposDir, tt.wantStdout) + "\n"
			}
			if string(ghArgs) != wantGh {
				t.Errorf("gh arguments = %q, want %q", ghArgs, wantGh)
			}
		})
	}
}

package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fakeQlone stands in for the qlone script: it prints FAKE_REPO, or fails for
// the repository "fail".
const fakeQlone = `#!/bin/sh
[ "$1" = fail ] && exit 1
echo "$FAKE_REPO"
`

func TestAliasesOutputPerShell(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    string
		wantErr bool
	}{
		{name: "bash and zsh without argument", want: "alias k='kubectl'"},
		{name: "fish", args: []string{"fish"}, want: "abbr -a k kubectl"},
		{name: "unknown shell", args: []string{"nu"}, wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out strings.Builder
			rootCmd.SetOut(&out)
			rootCmd.SetErr(&strings.Builder{})
			rootCmd.SetArgs(append([]string{"aliases"}, tt.args...))
			t.Cleanup(func() { rootCmd.SetOut(nil); rootCmd.SetErr(nil); rootCmd.SetArgs(nil) })

			err := rootCmd.Execute()

			if (err != nil) != tt.wantErr {
				t.Fatalf("machine aliases %v error = %v, want error %v", tt.args, err, tt.wantErr)
			}
			if !strings.Contains(out.String(), tt.want) {
				t.Errorf("machine aliases %v output misses %q", tt.args, tt.want)
			}
		})
	}
}

func TestQloneFunctionChangesIntoTheRepository(t *testing.T) {
	bash, err := exec.LookPath("bash")
	if err != nil {
		t.Fatalf("bash not found: %v", err)
	}

	binDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(binDir, "qlone"), []byte(fakeQlone), 0755); err != nil {
		t.Fatalf("writing fake qlone: %v", err)
	}
	aliases := filepath.Join(t.TempDir(), "aliases.sh")
	if err := os.WriteFile(aliases, []byte(aliasesContent), 0644); err != nil {
		t.Fatalf("writing aliases: %v", err)
	}
	repo := t.TempDir()

	cmd := exec.Command(bash, "-c", `source "$1" 2>/dev/null
cd /; qlone dotfiles; echo "ok status=$? pwd=$PWD"
cd /; qlone fail; echo "fail status=$? pwd=$PWD"`, "_", aliases)
	cmd.Env = []string{
		"HOME=" + t.TempDir(),
		"PATH=" + binDir + string(os.PathListSeparator) + "/usr/bin:/bin",
		"FAKE_REPO=" + repo,
	}
	output, err := cmd.Output()
	if err != nil {
		t.Fatalf("running qlone in bash: %v", err)
	}

	for _, want := range []string{"ok status=0 pwd=" + repo, "fail status=1 pwd=/"} {
		if !strings.Contains(string(output), want+"\n") {
			t.Errorf("output %q misses %q", output, want)
		}
	}
}

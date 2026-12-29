package setupenvs

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/modell-aachen/machine/internal/output"
)

const (
	// fakeOpScript copies the template to the output file, like `op inject`
	// with every reference already resolved.
	fakeOpScript = `#!/bin/sh
[ "${FAKE_INJECT_EXIT:-0}" = 0 ] || exit "$FAKE_INJECT_EXIT"
cp "$3" "$5"
`
	// fakeDevboxScript exports the injected secrets, like env_from does.
	fakeDevboxScript = `#!/bin/sh
sed 's/^/export /' "$FAKE_ENV_FILE"
`
)

func writeExecutable(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0755); err != nil {
		t.Fatalf("writing %s: %v", path, err)
	}
}

func TestInjectSecrets(t *testing.T) {
	tests := []struct {
		name       string
		injectExit string
		wantErr    bool
		wantSecret string
	}{
		{"injected secrets reach the running process", "0", false, "new"},
		{"failed injection keeps the current environment", "1", true, "old"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			home, binDir := t.TempDir(), t.TempDir()
			writeExecutable(t, filepath.Join(binDir, "op"), fakeOpScript)
			writeExecutable(t, filepath.Join(binDir, "devbox"), fakeDevboxScript)

			tplPath := filepath.Join(home, "env.tpl")
			envPath := filepath.Join(home, ".env")
			if err := os.WriteFile(tplPath, []byte("FAKE_SECRET='new'\n"), 0600); err != nil {
				t.Fatalf("writing template: %v", err)
			}

			t.Setenv("HOME", home)
			t.Setenv("PATH", binDir+string(os.PathListSeparator)+os.Getenv("PATH"))
			t.Setenv("FAKE_INJECT_EXIT", tt.injectExit)
			t.Setenv("FAKE_ENV_FILE", envPath)
			t.Setenv("FAKE_SECRET", "old")
			t.Setenv("GITHUB_TOKEN", "")

			out, err := output.New()
			if err != nil {
				t.Fatalf("output.New(): %v", err)
			}
			t.Cleanup(func() { _ = out.Close() })

			if err := injectSecrets(out, tplPath, envPath); (err != nil) != tt.wantErr {
				t.Fatalf("injectSecrets() error = %v, wantErr %v", err, tt.wantErr)
			}
			if got := os.Getenv("FAKE_SECRET"); got != tt.wantSecret {
				t.Errorf("FAKE_SECRET = %q, want %q", got, tt.wantSecret)
			}
		})
	}
}

func TestLastNonEmptyLine(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want string
	}{
		{
			name: "single line",
			in:   "boom",
			want: "boom",
		},
		{
			name: "trailing blank lines are ignored",
			in:   "first\nlast error\n\n  \n",
			want: "last error",
		},
		{
			name: "op error on last line",
			in:   "[ERROR] 2026/06/25 \"GitHub Plugin Marketplace Token\" isn't an item in the \"Entwicklung\" vault",
			want: "[ERROR] 2026/06/25 \"GitHub Plugin Marketplace Token\" isn't an item in the \"Entwicklung\" vault",
		},
		{
			name: "empty input falls back",
			in:   "   \n\n",
			want: "unknown error",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := lastNonEmptyLine(tt.in); got != tt.want {
				t.Errorf("lastNonEmptyLine() = %q, want %q", got, tt.want)
			}
		})
	}
}

package completions

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/modell-aachen/machine/internal/output"
	"github.com/modell-aachen/machine/internal/platform"
)

// fakeCompletionScript prints a completion that names the command, its
// arguments and FAKE_COMPLETION_VERSION, so a changed version changes the output.
const fakeCompletionScript = `#!/bin/sh
echo "# $(basename "$0") $* ${FAKE_COMPLETION_VERSION:-1}"
`

// setupFish fakes machine and devbox on PATH and points HOME and
// XDG_CONFIG_HOME to temp dirs. It returns fish's config dir, which only
// exists if withFish is true.
func setupFish(t *testing.T, withFish bool) (out *output.Context, fishDir string) {
	t.Helper()

	binDir := t.TempDir()
	for _, cmd := range []string{"machine", "devbox"} {
		if err := os.WriteFile(filepath.Join(binDir, cmd), []byte(fakeCompletionScript), 0755); err != nil {
			t.Fatalf("writing fake %s: %v", cmd, err)
		}
	}

	configDir := t.TempDir()
	fishDir = filepath.Join(configDir, "fish")
	if withFish {
		if err := os.MkdirAll(fishDir, 0755); err != nil {
			t.Fatalf("creating fish config dir: %v", err)
		}
	}

	t.Setenv("HOME", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", configDir)
	t.Setenv("PATH", binDir+string(os.PathListSeparator)+"/usr/bin:/bin")
	t.Setenv("FAKE_COMPLETION_VERSION", "1")

	out, err := output.New()
	if err != nil {
		t.Fatalf("output.New(): %v", err)
	}
	t.Cleanup(func() { _ = out.Close() })

	return out, fishDir
}

func readCompletion(t *testing.T, fishDir, cmd string) string {
	t.Helper()
	content, err := os.ReadFile(filepath.Join(fishDir, "completions", cmd+".fish"))
	if err != nil {
		t.Fatalf("reading %s completion for fish: %v", cmd, err)
	}
	return string(content)
}

func TestRunInstallsFishCompletions(t *testing.T) {
	out, fishDir := setupFish(t, true)

	if err := Run(out, platform.Platform("darwin")); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	for _, cmd := range []string{"machine", "devbox"} {
		want := "# " + cmd + " completion fish 1\n"
		if got := readCompletion(t, fishDir, cmd); got != want {
			t.Errorf("%s completion for fish = %q, want %q", cmd, got, want)
		}
	}
}

func TestRunUpdatesOutdatedFishCompletions(t *testing.T) {
	out, fishDir := setupFish(t, true)
	if err := Run(out, platform.Platform("darwin")); err != nil {
		t.Fatalf("first Run() error = %v", err)
	}

	t.Setenv("FAKE_COMPLETION_VERSION", "2")
	if err := Run(out, platform.Platform("darwin")); err != nil {
		t.Fatalf("second Run() error = %v", err)
	}

	if got, want := readCompletion(t, fishDir, "machine"), "# machine completion fish 2\n"; got != want {
		t.Errorf("machine completion for fish = %q, want %q", got, want)
	}
}

func TestRunSkipsFishCompletionsWithoutFish(t *testing.T) {
	out, fishDir := setupFish(t, false)

	if err := Run(out, platform.Platform("darwin")); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	if _, err := os.Stat(fishDir); !os.IsNotExist(err) {
		t.Errorf("fish config dir was created without fish being set up (stat error = %v)", err)
	}
}

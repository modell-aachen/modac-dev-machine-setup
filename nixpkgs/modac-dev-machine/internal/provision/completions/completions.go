package completions

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"

	"github.com/modell-aachen/machine/internal/output"
	"github.com/modell-aachen/machine/internal/platform"
	"github.com/modell-aachen/machine/internal/util"
)

type completion struct {
	cmd        string
	version    string
	subcommand string
}

// Run installs shell completions for various tools
func Run(out *output.Context, plat platform.Platform) error {
	_ = plat
	homeDir, err := os.UserHomeDir()
	if err != nil {
		return fmt.Errorf("failed to get home directory: %w", err)
	}

	shells := []string{"bash", "zsh"}
	completions := []completion{
		{"machine", "1_0_0", "completion"},
		{"flux", "2_5_1", "completion"},
		{"op", "2_30_3", "completion"},
		{"helm", "3_17_3", "completion"},
		{"kubectl", "1_32_3", "completion"},
		{"kubie", "0_25_4", "generate-completion"},
	}

	for _, shell := range shells {
		for _, comp := range completions {
			if err := Install(out, homeDir, shell, comp.cmd, comp.version, comp.subcommand); err != nil {
				// Log error but continue with other completions
				out.Info(fmt.Sprintf("Warning: failed to install %s completion for %s: %v", comp.cmd, shell, err))
			}
		}
	}

	// fish itself or the devbox profile ships the fish completions of the other tools.
	for _, cmd := range []string{"machine", "devbox"} {
		if err := installFish(out, homeDir, cmd, "completion"); err != nil {
			out.Info(fmt.Sprintf("Warning: failed to install %s completion for fish: %v", cmd, err))
		}
	}

	return nil
}

// installFish writes the fish completion of cmd to fish's completions dir, which
// fish autoloads from. fish needs the file name <cmd>.fish, so there is no
// version in it: the file is regenerated and only rewritten if it changed.
func installFish(out *output.Context, homeDir, cmd, subcommand string) error {
	configDir := os.Getenv("XDG_CONFIG_HOME")
	if configDir == "" {
		configDir = filepath.Join(homeDir, ".config")
	}
	fishDir := filepath.Join(configDir, "fish")
	if !util.FileExists(fishDir) {
		return nil // Skip if fish is not set up
	}

	completion, err := exec.Command(cmd, subcommand, "fish").Output()
	if err != nil {
		return fmt.Errorf("failed to generate completion: %w", err)
	}

	completionPath := filepath.Join(fishDir, "completions", cmd+".fish")
	if existing, err := os.ReadFile(completionPath); err == nil && bytes.Equal(existing, completion) {
		out.Skipped(fmt.Sprintf("%s completion for fish already installed", cmd))
		return nil
	}

	out.Step(fmt.Sprintf("Installing %s completion for fish", cmd))
	if err := os.MkdirAll(filepath.Dir(completionPath), 0755); err != nil {
		return fmt.Errorf("failed to create completions directory: %w", err)
	}
	if err := os.WriteFile(completionPath, completion, 0644); err != nil {
		return fmt.Errorf("failed to write completion file: %w", err)
	}

	return nil
}

func Install(out *output.Context, homeDir, shell, cmd, version, subcommand string) error {
	shellPath := filepath.Join(homeDir, fmt.Sprintf(".%src", shell))
	completionsPath := filepath.Join(homeDir, fmt.Sprintf(".%s_completions", shell))
	cmdCompletionPath := filepath.Join(completionsPath, fmt.Sprintf("%s_%s.sh", cmd, version))

	// Check if shell rc file exists and completion doesn't exist yet
	if !util.FileExists(shellPath) {
		return nil // Skip if shell rc doesn't exist
	}

	if util.FileExists(cmdCompletionPath) {
		out.Skipped(fmt.Sprintf("%s completion for %s already installed", cmd, shell))
		return nil
	}

	// Create completions directory
	if err := os.MkdirAll(completionsPath, 0755); err != nil {
		return fmt.Errorf("failed to create completions directory: %w", err)
	}

	// Remove old completion files for this command
	pattern := filepath.Join(completionsPath, fmt.Sprintf("%s*.sh", cmd))
	matches, err := filepath.Glob(pattern)
	if err == nil {
		for _, match := range matches {
			os.Remove(match)
		}
	}

	// Generate completion
	out.Step(fmt.Sprintf("Installing %s completion for %s", cmd, shell))
	completionCmd := exec.Command(cmd, subcommand, shell)
	completionOutput, err := completionCmd.Output()
	if err != nil {
		return fmt.Errorf("failed to generate completion: %w", err)
	}

	// Write completion to file
	if err := os.WriteFile(cmdCompletionPath, completionOutput, 0644); err != nil {
		return fmt.Errorf("failed to write completion file: %w", err)
	}

	return nil
}

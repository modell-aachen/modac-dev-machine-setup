package devbox

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/modell-aachen/machine/internal/output"
)

const (
	gitHubTokenEnv          = "GITHUB_TOKEN"
	gitHubTokenCheckTimeout = 10 * time.Second
)

// gitHubTokenCheckURL needs no scopes and doesn't count against the rate limit.
var gitHubTokenCheckURL = "https://api.github.com/rate_limit"

// dropRejectedGitHubToken removes GITHUB_TOKEN from the current process if
// GitHub rejects it. GitHub answers requests for public files with 404 when they
// carry an invalid token, so devbox would report its plugins as missing, and gh
// would prefer the invalid token over its stored login.
func dropRejectedGitHubToken(out *output.Context) error {
	token := os.Getenv(gitHubTokenEnv)
	if token == "" {
		return nil
	}

	rejected, err := gitHubRejectsToken(token)
	if err != nil {
		out.Skipped(fmt.Sprintf("Could not check %s: %v", gitHubTokenEnv, err))
		return nil
	}
	if !rejected {
		return nil
	}

	out.Failure(fmt.Sprintf("GitHub rejects %s (expired or revoked), continuing without it. "+
		"If this persists, renew the token in 1Password (see the README)", gitHubTokenEnv))
	if err := os.Unsetenv(gitHubTokenEnv); err != nil {
		return fmt.Errorf("failed to unset %s: %w", gitHubTokenEnv, err)
	}
	return nil
}

func gitHubRejectsToken(token string) (bool, error) {
	req, err := http.NewRequest(http.MethodGet, gitHubTokenCheckURL, nil)
	if err != nil {
		return false, err
	}
	req.Header.Set("Authorization", "token "+token)

	client := &http.Client{Timeout: gitHubTokenCheckTimeout}
	resp, err := client.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	return resp.StatusCode == http.StatusUnauthorized, nil
}

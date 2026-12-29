package devbox

import (
	"net/http"
	"net/http/httptest"
	"os"
	"testing"
)

const (
	rejectedToken = "rejected-token"
	validToken    = "valid-token"
	limitedToken  = "limited-token"
)

// setupFakeGitHub serves a GitHub API that answers 401 for rejectedToken, 403
// for limitedToken and 200 for everything else.
func setupFakeGitHub(t *testing.T) *httptest.Server {
	t.Helper()

	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.Header.Get("Authorization") {
		case "token " + rejectedToken:
			w.WriteHeader(http.StatusUnauthorized)
		case "token " + limitedToken:
			w.WriteHeader(http.StatusForbidden)
		}
	}))
	t.Cleanup(server.Close)

	original := gitHubTokenCheckURL
	gitHubTokenCheckURL = server.URL
	t.Cleanup(func() { gitHubTokenCheckURL = original })

	return server
}

func TestDropRejectedGitHubToken(t *testing.T) {
	tests := []struct {
		name    string
		token   string
		offline bool
		want    string
	}{
		{"rejected token is dropped", rejectedToken, false, ""},
		{"valid token is kept", validToken, false, validToken},
		{"token is kept on other API errors", limitedToken, false, limitedToken},
		{"token is kept when GitHub is unreachable", rejectedToken, true, rejectedToken},
		{"missing token is fine", "", false, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _ := setupFakeDevbox(t, "0", "0")
			server := setupFakeGitHub(t)
			if tt.offline {
				server.Close()
			}
			t.Setenv(gitHubTokenEnv, tt.token)

			if err := dropRejectedGitHubToken(out); err != nil {
				t.Fatalf("dropRejectedGitHubToken() error = %v", err)
			}

			if got := os.Getenv(gitHubTokenEnv); got != tt.want {
				t.Errorf("%s = %q, want %q", gitHubTokenEnv, got, tt.want)
			}
		})
	}
}

func TestGlobalUpdateWithRejectedToken(t *testing.T) {
	tests := []struct {
		name          string
		shellenvToken string
		want          string
	}{
		{"stale token from env_from does not come back", rejectedToken, ""},
		{"valid token from env_from replaces the rejected one", validToken, validToken},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			out, _ := setupFakeDevbox(t, "0", "0")
			setupFakeGitHub(t)
			t.Setenv(gitHubTokenEnv, rejectedToken)
			t.Setenv("FAKE_FAIL_ON_TOKEN", rejectedToken)
			t.Setenv("FAKE_SHELLENV_TOKEN", tt.shellenvToken)

			if err := GlobalUpdate(out); err != nil {
				t.Fatalf("GlobalUpdate() error = %v, devbox still got the rejected token", err)
			}

			if got := os.Getenv(gitHubTokenEnv); got != tt.want {
				t.Errorf("%s = %q, want %q", gitHubTokenEnv, got, tt.want)
			}
		})
	}
}

func TestProvisionRecoversFromExpiredToken(t *testing.T) {
	out, _ := setupFakeDevbox(t, "0", "0")
	setupFakeGitHub(t)
	t.Setenv(gitHubTokenEnv, rejectedToken)
	t.Setenv("FAKE_FAIL_ON_TOKEN", rejectedToken)
	t.Setenv("FAKE_SHELLENV_TOKEN", rejectedToken)

	if err := GlobalUpdate(out); err != nil {
		t.Fatalf("devbox-update failed with the expired token: %v", err)
	}

	t.Setenv("FAKE_SHELLENV_TOKEN", validToken)
	if err := RefreshGlobalEnv(out); err != nil {
		t.Fatalf("refresh after setup-envs failed: %v", err)
	}

	if got := os.Getenv(gitHubTokenEnv); got != validToken {
		t.Errorf("%s = %q, want the renewed token", gitHubTokenEnv, got)
	}
}

package gcloudworkforcelogin

import (
	"bytes"
	"errors"
	"testing"
)

func TestEmbeddedExecutable(t *testing.T) {
	if !bytes.HasPrefix(execScript, []byte("#!")) {
		t.Error("embedded executable is missing a shebang")
	}
	for _, want := range []string{
		"get-token",
		"ExecCredential",
		"--login",
		"--has-session",
		"--check",
		"--force-refresh",
		"--logout",
		"refresh_token",
	} {
		if !bytes.Contains(execScript, []byte(want)) {
			t.Errorf("embedded executable does not contain %q", want)
		}
	}
}

func TestAzureRefreshRejected(t *testing.T) {
	tests := []struct {
		name string
		err  error
		want bool
	}{
		{
			name: "sign-in frequency expired the refresh token",
			err:  errors.New("exit status 1: ariadne-gcp-workforce-login: Azure refresh failed: AADSTS70043: The refresh token has expired or is invalid due to sign-in frequency checks by conditional access."),
			want: true,
		},
		{
			name: "refresh token expired from inactivity",
			err:  errors.New("exit status 1: ariadne-gcp-workforce-login: Azure refresh failed: AADSTS700082: The refresh token has expired due to inactivity."),
			want: true,
		},
		{
			name: "STS exchange failed",
			err:  errors.New("exit status 1: ariadne-gcp-workforce-login: STS exchange failed: PERMISSION_DENIED"),
			want: false,
		},
		{
			name: "Azure unreachable",
			err:  errors.New("exit status 1: ariadne-gcp-workforce-login: Azure token request failed"),
			want: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := azureRefreshRejected(tt.err); got != tt.want {
				t.Errorf("azureRefreshRejected() = %v, want %v", got, tt.want)
			}
		})
	}
}

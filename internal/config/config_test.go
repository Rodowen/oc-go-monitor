package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// saveEnv stores current env vars and returns a restore function.
func saveEnv(keys ...string) func() {
	orig := make(map[string]string)
	for _, k := range keys {
		orig[k] = os.Getenv(k)
	}
	return func() {
		for k, v := range orig {
			if v == "" {
				os.Unsetenv(k)
			} else {
				os.Setenv(k, v)
			}
		}
	}
}

func TestLoadCredentials(t *testing.T) {
	tests := []struct {
		name       string
		envWS      string // "" means unset
		envAuth    string // "" means unset
		configJSON string // "" means no config file
		wantWS     string
		wantAuth   string
		wantErr    bool
		errMsg     string // substring check if wantErr
	}{
		{
			name:    "env vars only",
			envWS:   "ws-123",
			envAuth: "cookie-abc",
			wantWS:  "ws-123",
			wantAuth: "cookie-abc",
		},
		{
			name:       "config file fallback",
			envWS:      "",
			envAuth:    "",
			configJSON: `{"workspace_id": "ws-file", "auth_cookie": "cookie-file"}`,
			wantWS:     "ws-file",
			wantAuth:   "cookie-file",
		},
		{
			name:       "env overrides file",
			envWS:      "ws-env",
			envAuth:    "cookie-env",
			configJSON: `{"workspace_id": "ws-file", "auth_cookie": "cookie-file"}`,
			wantWS:     "ws-env",
			wantAuth:   "cookie-env",
		},
		{
			name:    "missing credentials",
			envWS:   "",
			envAuth: "",
			wantErr: true,
			errMsg:  "OPENCODE_GO_WORKSPACE_ID",
		},
		{
			name:       "invalid config JSON",
			envWS:      "",
			envAuth:    "",
			configJSON: `{invalid json}`,
			wantErr:    true,
			errMsg:     "invalid config JSON",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			restore := saveEnv("OPENCODE_GO_WORKSPACE_ID", "OPENCODE_GO_AUTH_COOKIE")
			defer restore()

			if tt.envWS == "" {
				os.Unsetenv("OPENCODE_GO_WORKSPACE_ID")
			} else {
				os.Setenv("OPENCODE_GO_WORKSPACE_ID", tt.envWS)
			}

			if tt.envAuth == "" {
				os.Unsetenv("OPENCODE_GO_AUTH_COOKIE")
			} else {
				os.Setenv("OPENCODE_GO_AUTH_COOKIE", tt.envAuth)
			}

			// Set up config file override.
			configDir := t.TempDir()
			configFile := filepath.Join(configDir, "config.json")
			if tt.configJSON != "" {
				if err := os.WriteFile(configFile, []byte(tt.configJSON), 0644); err != nil {
					t.Fatalf("failed to write config file: %v", err)
				}
			}

			origConfigPath := configFilePath
			configFilePath = func() string { return configFile }
			defer func() { configFilePath = origConfigPath }()

			got, err := LoadCredentials()

			if tt.wantErr {
				if err == nil {
					t.Fatal("expected error, got nil")
				}
				if tt.errMsg != "" && !strings.Contains(err.Error(), tt.errMsg) {
					t.Errorf("error = %q, want substring %q", err.Error(), tt.errMsg)
				}
				return
			}

			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if got.WorkspaceID != tt.wantWS {
				t.Errorf("WorkspaceID = %q, want %q", got.WorkspaceID, tt.wantWS)
			}
			if got.AuthCookie != tt.wantAuth {
				t.Errorf("AuthCookie = %q, want %q", got.AuthCookie, tt.wantAuth)
			}
		})
	}
}

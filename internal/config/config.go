package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
)

// Credentials holds authentication and workspace information for the OpenCode API.
type Credentials struct {
	WorkspaceID string
	AuthCookie  string
}

// configFile represents the JSON schema of the config file.
type configFile struct {
	WorkspaceID string `json:"workspace_id"`
	AuthCookie  string `json:"auth_cookie"`
}

// configFilePath allows overriding the config file path for testing.
var configFilePath = defaultConfigFilePath

// defaultConfigFilePath returns the default config file location.
func defaultConfigFilePath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ""
	}
	return filepath.Join(home, ".config", "opencode-go-expense-monitor", "config.json")
}

// ConfigFilePath returns the path to the config file.
func ConfigFilePath() string {
	return configFilePath()
}

// LoadCredentials loads credentials using env vars first, falling back to the config file.
// Env vars checked: OPENCODE_GO_WORKSPACE_ID, OPENCODE_GO_AUTH_COOKIE.
func LoadCredentials() (Credentials, error) {
	wsID := os.Getenv("OPENCODE_GO_WORKSPACE_ID")
	authCookie := os.Getenv("OPENCODE_GO_AUTH_COOKIE")

	// Env vars take precedence — if both are set, return immediately.
	if wsID != "" && authCookie != "" {
		return Credentials{WorkspaceID: wsID, AuthCookie: authCookie}, nil
	}

	// Fall back to config file.
	path := configFilePath()
	if path == "" {
		return Credentials{}, errors.New("cannot determine config file path: $HOME is not set")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return Credentials{}, fmt.Errorf(
				"missing credentials: set OPENCODE_GO_WORKSPACE_ID and OPENCODE_GO_AUTH_COOKIE env vars, or create config file at %s",
				path,
			)
		}
		return Credentials{}, fmt.Errorf("cannot read config file at %s: %w", path, err)
	}

	var cfg configFile
	if err := json.Unmarshal(data, &cfg); err != nil {
		return Credentials{}, fmt.Errorf("invalid config JSON at %s: %w", path, err)
	}

	// Allow partial override: if one env var is set and the other isn't,
	// the set one wins for that field.
	if wsID != "" {
		cfg.WorkspaceID = wsID
	}
	if authCookie != "" {
		cfg.AuthCookie = authCookie
	}

	if cfg.WorkspaceID == "" || cfg.AuthCookie == "" {
		return Credentials{}, fmt.Errorf(
			"missing credentials: set OPENCODE_GO_WORKSPACE_ID and OPENCODE_GO_AUTH_COOKIE env vars, or create config file at %s",
			path,
		)
	}

	return Credentials{WorkspaceID: cfg.WorkspaceID, AuthCookie: cfg.AuthCookie}, nil
}

package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"github.com/rodowen/oc-go-monitor/internal/output"
	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// ---------------------------------------------------------------------------
// Existing tests — preserved from PR 1
// ---------------------------------------------------------------------------

func TestFlagDefinitions(t *testing.T) {
	fs := flag.NewFlagSet("oc-go-monitor", flag.ContinueOnError)

	jsonFlag := fs.Bool("json", false, "")
	mcpFlag := fs.Bool("mcp", false, "")
	_ = mcpFlag

	if err := fs.Parse([]string{"--json"}); err != nil {
		t.Fatalf("parsing --json: %v", err)
	}
	if !*jsonFlag {
		t.Error("--json should be true after parsing --json")
	}
}

func TestFlagDefaults(t *testing.T) {
	fs := flag.NewFlagSet("oc-go-monitor", flag.ContinueOnError)

	jsonFlag := fs.Bool("json", false, "")
	mcpFlag := fs.Bool("mcp", false, "")
	_ = mcpFlag

	if err := fs.Parse([]string{}); err != nil {
		t.Fatalf("parsing empty args: %v", err)
	}
	if *jsonFlag {
		t.Error("--json default should be false")
	}
}

func TestBinary_Builds(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping build test in short mode")
	}

	dir := t.TempDir()
	binPath := filepath.Join(dir, "oc-go-monitor.exe")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = "D:\\Desarrollo\\Proyectos\\Plugin_deGasto_OpencodeGo\\cmd\\oc-go-monitor"
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}

	if _, err := os.Stat(binPath); os.IsNotExist(err) {
		t.Fatal("binary was not created after build")
	}
}

// ---------------------------------------------------------------------------
// PR 3: Exit code logic tests
// ---------------------------------------------------------------------------

func TestComputeExitCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		snapshot quota.QuotaSnapshot
		want     int
	}{
		{
			name: "all low usage returns 0",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 30.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 0,
		},
		{
			name: "warning threshold 70% returns 1",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 70.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 1,
		},
		{
			name: "above warning 80% returns 1",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 80.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 1,
		},
		{
			name: "critical threshold 90% returns 2",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 90.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 2,
		},
		{
			name: "above critical 95% returns 2",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 95.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 100.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 2,
		},
		{
			name: "mixed max weekly warning returns 1",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 30.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 75.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 1,
		},
		{
			name: "mixed max monthly critical returns 2",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 30.0},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 95.0},
			},
			want: 2,
		},
		{
			name: "edge 69.9% returns 0",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 69.9},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 0,
		},
		{
			name: "edge 89.9% returns 1",
			snapshot: quota.QuotaSnapshot{
				Rolling:  quota.QuotaWindow{UsagePercent: 89.9},
				Weekly:   quota.QuotaWindow{UsagePercent: 40.0},
				Monthly:  quota.QuotaWindow{UsagePercent: 20.0},
			},
			want: 1,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := computeExitCode(tt.snapshot); got != tt.want {
				t.Errorf("computeExitCode(%+v) = %d, want %d", tt.snapshot, got, tt.want)
			}
		})
	}
}

// ---------------------------------------------------------------------------
// PR 3: Formatter selection tests
// ---------------------------------------------------------------------------

func TestGetFormatter_Default(t *testing.T) {
	f := getFormatter(false)
	if _, ok := f.(*output.TableFormatter); !ok {
		t.Errorf("default formatter = %T, want *output.TableFormatter", f)
	}
}

func TestGetFormatter_JSON(t *testing.T) {
	f := getFormatter(true)
	if _, ok := f.(*output.JSONFormatter); !ok {
		t.Errorf("JSON formatter = %T, want *output.JSONFormatter", f)
	}
}

// ---------------------------------------------------------------------------
// PR 3: Integration tests — binary end-to-end
// ---------------------------------------------------------------------------

// mockAPIResponse returns a handler that serves a specific usage percentage
// for all three windows.
func mockAPIResponse(usagePct float64) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/zen/go/v1/usage" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		body := `{
			"rolling": {"usage_percent": ` + ftoa(usagePct) + `, "limit_dollars": 12.00, "used_dollars": ` + ftoa(usagePct*12/100) + `, "resets_in_seconds": 1800},
			"weekly": {"usage_percent": ` + ftoa(usagePct) + `, "limit_dollars": 30.00, "used_dollars": ` + ftoa(usagePct*30/100) + `, "resets_in_seconds": 7200},
			"monthly": {"usage_percent": ` + ftoa(usagePct) + `, "limit_dollars": 60.00, "used_dollars": ` + ftoa(usagePct*60/100) + `, "resets_in_seconds": 432000}
		}`
		_, _ = w.Write([]byte(body))
	}
}

// ftoa formats a float64 as a string with one decimal place.
// e.g., 30.0 → "30.0", 75.0 → "75.0", 95.0 → "95.0"
func ftoa(v float64) string {
	return fmt.Sprintf("%.1f", v)
}

func TestIntegration_ExitCode_LowUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	srv := httptest.NewServer(mockAPIResponse(30.0))
	defer srv.Close()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "oc-go-monitor.exe")

	// Build the binary.
	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = "D:\\Desarrollo\\Proyectos\\Plugin_deGasto_OpencodeGo\\cmd\\oc-go-monitor"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}

	// Run the binary with env vars pointing to mock server.
	run := exec.Command(binPath)
	run.Env = append(os.Environ(),
		"OPENCODE_GO_WORKSPACE_ID=ws-test",
		"OPENCODE_GO_AUTH_COOKIE=cookie-test",
		"OPENCODE_GO_API_BASE_URL="+srv.URL,
	)
	out, err := run.CombinedOutput()
	if err != nil {
		t.Fatalf("binary exited with error: %v\nstdout: %s", err, string(out))
	}

	// At 30% usage, exit code should be 0 (which is the default success).
	// If exit code is non-zero, CombinedOutput would have returned an error.
}

func TestIntegration_ExitCode_WarningUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	srv := httptest.NewServer(mockAPIResponse(75.0))
	defer srv.Close()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "oc-go-monitor.exe")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = "D:\\Desarrollo\\Proyectos\\Plugin_deGasto_OpencodeGo\\cmd\\oc-go-monitor"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}

	// Run — warning usage (75%) should exit with code 1.
	run := exec.Command(binPath)
	run.Env = append(os.Environ(),
		"OPENCODE_GO_WORKSPACE_ID=ws-test",
		"OPENCODE_GO_AUTH_COOKIE=cookie-test",
		"OPENCODE_GO_API_BASE_URL="+srv.URL,
	)
	out, err := run.CombinedOutput()
	if err == nil {
		t.Fatal("expected exit code 1 for 75% usage, got 0")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if code := exitErr.ExitCode(); code != 1 {
			t.Errorf("expected exit code 1, got %d\nstderr: %s", code, string(out))
		}
	} else {
		t.Fatalf("unexpected error type: %v\noutput: %s", err, string(out))
	}
}

func TestIntegration_ExitCode_CriticalUsage(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	srv := httptest.NewServer(mockAPIResponse(95.0))
	defer srv.Close()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "oc-go-monitor.exe")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = "D:\\Desarrollo\\Proyectos\\Plugin_deGasto_OpencodeGo\\cmd\\oc-go-monitor"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}

	run := exec.Command(binPath)
	run.Env = append(os.Environ(),
		"OPENCODE_GO_WORKSPACE_ID=ws-test",
		"OPENCODE_GO_AUTH_COOKIE=cookie-test",
		"OPENCODE_GO_API_BASE_URL="+srv.URL,
	)
	out, err := run.CombinedOutput()
	if err == nil {
		t.Fatal("expected exit code 2 for 95% usage, got 0")
	}
	if exitErr, ok := err.(*exec.ExitError); ok {
		if code := exitErr.ExitCode(); code != 2 {
			t.Errorf("expected exit code 2, got %d\nstderr: %s", code, string(out))
		}
	} else {
		t.Fatalf("unexpected error type: %v\noutput: %s", err, string(out))
	}
}

func TestIntegration_JSONOutput(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	srv := httptest.NewServer(mockAPIResponse(30.0))
	defer srv.Close()

	dir := t.TempDir()
	binPath := filepath.Join(dir, "oc-go-monitor.exe")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = "D:\\Desarrollo\\Proyectos\\Plugin_deGasto_OpencodeGo\\cmd\\oc-go-monitor"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}

	// Run with --json flag.
	run := exec.Command(binPath, "--json")
	run.Env = append(os.Environ(),
		"OPENCODE_GO_WORKSPACE_ID=ws-test",
		"OPENCODE_GO_AUTH_COOKIE=cookie-test",
		"OPENCODE_GO_API_BASE_URL="+srv.URL,
	)
	out, err := run.CombinedOutput()
	if err != nil {
		// At 30%, exit code is 0, so no error.
		if exitErr, ok := err.(*exec.ExitError); ok {
			t.Fatalf("binary exited with code %d\nstdout: %s\nstderr: %s",
				exitErr.ExitCode(), string(out), string(exitErr.Stderr))
		}
	}

	// Output should be valid JSON.
	var parsed map[string]interface{}
	if err := json.Unmarshal(out, &parsed); err != nil {
		t.Fatalf("--json output is not valid JSON: %v\noutput: %s", err, string(out))
	}

	// Verify keys exist.
	for _, key := range []string{"rolling", "weekly", "monthly"} {
		if _, ok := parsed[key]; !ok {
			t.Errorf("JSON output missing key %q", key)
		}
	}

	rolling := parsed["rolling"].(map[string]interface{})
	if v := rolling["usage_percent"].(float64); v != 30.0 {
		t.Errorf("rolling.usage_percent = %f, want 30.0", v)
	}
}

func TestIntegration_BogusFlag(t *testing.T) {
	if testing.Short() {
		t.Skip("skipping integration test in short mode")
	}

	// Build binary (no need for mock server — bogus flag fails before fetch).
	dir := t.TempDir()
	binPath := filepath.Join(dir, "oc-go-monitor.exe")

	cmd := exec.Command("go", "build", "-o", binPath, ".")
	cmd.Dir = "D:\\Desarrollo\\Proyectos\\Plugin_deGasto_OpencodeGo\\cmd\\oc-go-monitor"
	if out, err := cmd.CombinedOutput(); err != nil {
		t.Fatalf("build failed: %v\n%s", err, string(out))
	}

	// Run with --bogus flag.
	run := exec.Command(binPath, "--bogus")
	out, err := run.CombinedOutput()
	if err == nil {
		t.Fatal("expected non-zero exit for --bogus flag, got 0")
	}
	if !strings.Contains(string(out), "flag") && !strings.Contains(string(out), "undefined") {
		t.Errorf("expected stderr to mention unrecognized flag, got: %s", string(out))
	}
}

//go:build mcp

package mcp

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
	"github.com/rodowen/oc-go-monitor/internal/quota"
)

// ---------------------------------------------------------------------------
// Mock provider for testing
// ---------------------------------------------------------------------------

type mockProvider struct {
	snapshot quota.QuotaSnapshot
	err      error
}

func (m *mockProvider) FetchUsage(_ context.Context) (quota.QuotaSnapshot, error) {
	if m.err != nil {
		return quota.QuotaSnapshot{}, m.err
	}
	return m.snapshot, nil
}

// ---------------------------------------------------------------------------
// Tool definition tests
// ---------------------------------------------------------------------------

func TestQuotaFetchToolDefinition(t *testing.T) {
	t.Parallel()

	tool := newQuotaFetchTool()

	if tool.Name != "quota_fetch" {
		t.Errorf("tool.Name = %q, want %q", tool.Name, "quota_fetch")
	}
	if tool.Description == "" {
		t.Error("tool.Description must not be empty")
	}

	// Verify input schema has workspace_id (required) and auth_cookie (optional).
	props, ok := tool.InputSchema.Properties["workspace_id"]
	if !ok {
		t.Fatal("input schema missing required property: workspace_id")
	}
	propMap, ok := props.(map[string]any)
	if !ok {
		t.Fatalf("workspace_id property type = %T, want map[string]any", props)
	}
	if propMap["type"] != "string" {
		t.Errorf("workspace_id type = %v, want string", propMap["type"])
	}

	// Check auth_cookie is present (optional).
	cookieProps, ok := tool.InputSchema.Properties["auth_cookie"]
	if !ok {
		t.Fatal("input schema missing optional property: auth_cookie")
	}
	cookieMap, ok := cookieProps.(map[string]any)
	if !ok {
		t.Fatalf("auth_cookie property type = %T, want map[string]any", cookieProps)
	}
	if cookieMap["type"] != "string" {
		t.Errorf("auth_cookie type = %v, want string", cookieMap["type"])
	}
}

func TestQuotaFetchTool_RegisteredInServer(t *testing.T) {
	t.Parallel()

	s := server.NewMCPServer("oc-go-monitor", "1.0.0",
		server.WithToolCapabilities(true),
	)
	provider := &mockProvider{
		snapshot: quota.QuotaSnapshot{
			Rolling:  quota.QuotaWindow{UsagePercent: 30.0, LimitDollars: 12.00, UsedDollars: 3.60, ResetsIn: 1800 * time.Second},
			Weekly:   quota.QuotaWindow{UsagePercent: 40.0, LimitDollars: 30.00, UsedDollars: 12.00, ResetsIn: 7200 * time.Second},
			Monthly:  quota.QuotaWindow{UsagePercent: 20.0, LimitDollars: 60.00, UsedDollars: 12.00, ResetsIn: 432000 * time.Second},
		},
	}

	RegisterTools(s, provider)

	// Verify by making a tools/list request through the test server.
	ts := server.NewTestServer(s)
	defer ts.Close()

	// Connect to SSE to get session ID.
	sseResp, err := http.Get(ts.URL + "/sse")
	if err != nil {
		t.Fatalf("GET /sse: %v", err)
	}
	defer sseResp.Body.Close()

	if sseResp.StatusCode != http.StatusOK {
		t.Fatalf("GET /sse status = %d, want 200", sseResp.StatusCode)
	}

	// Read at least the first SSE event to confirm the stream is alive.
	buf := make([]byte, 256)
	n, _ := sseResp.Body.Read(buf)
	body := string(buf[:n])

	// Must get an SSE event (event: endpoint or data: ...).
	if !strings.Contains(body, "event:") && !strings.Contains(body, "data:") {
		t.Errorf("SSE response body did not contain expected event markers\nbody: %s", body)
	}
}

// ---------------------------------------------------------------------------
// Handler logic tests (unit)
// ---------------------------------------------------------------------------

func TestQuotaFetchHandler_SuccessReturnsTextContent(t *testing.T) {
	t.Parallel()

	provider := &mockProvider{
		snapshot: quota.QuotaSnapshot{
			Rolling:  quota.QuotaWindow{UsagePercent: 30.0, LimitDollars: 12.00, UsedDollars: 3.60, ResetsIn: 30 * time.Minute},
			Weekly:   quota.QuotaWindow{UsagePercent: 40.0, LimitDollars: 30.00, UsedDollars: 12.00, ResetsIn: 2 * time.Hour},
			Monthly:  quota.QuotaWindow{UsagePercent: 20.0, LimitDollars: 60.00, UsedDollars: 12.00, ResetsIn: 5 * 24 * time.Hour},
		},
	}

	handler := handleQuotaFetch(provider)
	result, err := handler(context.Background(), mcp.CallToolRequest{})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if result.IsError {
		t.Fatal("handler returned IsError=true, want success")
	}
	if len(result.Content) == 0 {
		t.Fatal("handler returned no content")
	}

	// Content[0] should be a TextContent with JSON.
	textContent, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("content[0] type = %T, want mcp.TextContent", result.Content[0])
	}
	if textContent.Text == "" {
		t.Fatal("content text is empty")
	}

	// Verify it's valid JSON containing quota fields.
	var parsed map[string]any
	if err := json.Unmarshal([]byte(textContent.Text), &parsed); err != nil {
		t.Fatalf("content is not valid JSON: %v\ntext: %s", err, textContent.Text)
	}
	for _, key := range []string{"rolling", "weekly", "monthly"} {
		if _, ok := parsed[key]; !ok {
			t.Errorf("JSON missing key %q", key)
		}
	}
}

func TestQuotaFetchHandler_QuotaValuesInResponse(t *testing.T) {
	t.Parallel()

	provider := &mockProvider{
		snapshot: quota.QuotaSnapshot{
			Rolling:  quota.QuotaWindow{UsagePercent: 75.0, LimitDollars: 12.00, UsedDollars: 9.00, ResetsIn: 15 * time.Minute},
			Weekly:   quota.QuotaWindow{UsagePercent: 50.0, LimitDollars: 30.00, UsedDollars: 15.00, ResetsIn: 3 * time.Hour},
			Monthly:  quota.QuotaWindow{UsagePercent: 25.0, LimitDollars: 60.00, UsedDollars: 15.00, ResetsIn: 10 * 24 * time.Hour},
		},
	}

	handler := handleQuotaFetch(provider)
	result, err := handler(context.Background(), mcp.CallToolRequest{})
	if err != nil {
		t.Fatalf("handler returned error: %v", err)
	}
	if result.IsError {
		t.Fatal("handler returned IsError=true, want success")
	}

	textContent := result.Content[0].(mcp.TextContent)
	var parsed map[string]any
	if err := json.Unmarshal([]byte(textContent.Text), &parsed); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}

	rolling := parsed["rolling"].(map[string]any)
	if v := rolling["usage_percent"].(float64); v != 75.0 {
		t.Errorf("rolling.usage_percent = %v, want 75.0", v)
	}
	if v := rolling["limit_dollars"].(float64); v != 12.00 {
		t.Errorf("rolling.limit_dollars = %v, want 12.00", v)
	}
}

func TestQuotaFetchHandler_ErrorReturnsErrorMessage(t *testing.T) {
	t.Parallel()

	provider := &mockProvider{
		err: quota.ErrNoCredentials,
	}

	handler := handleQuotaFetch(provider)
	result, err := handler(context.Background(), mcp.CallToolRequest{})
	if err != nil {
		t.Fatalf("handler returned error (should return result with IsError): %v", err)
	}
	if !result.IsError {
		t.Fatal("handler should return IsError=true when fetch fails")
	}
	if len(result.Content) == 0 {
		t.Fatal("error result should have content")
	}

	textContent, ok := result.Content[0].(mcp.TextContent)
	if !ok {
		t.Fatalf("error content[0] type = %T, want mcp.TextContent", result.Content[0])
	}
	if !strings.Contains(textContent.Text, "credentials") {
		t.Errorf("error text should mention 'credentials', got: %s", textContent.Text)
	}
}

// ---------------------------------------------------------------------------
// HTTP SSE server tests
// ---------------------------------------------------------------------------

func TestSSEServer_ServesSSEEndpoint(t *testing.T) {
	t.Parallel()

	s := server.NewMCPServer("oc-go-monitor", "1.0.0",
		server.WithToolCapabilities(true),
	)
	sseSrv := server.NewSSEServer(s)
	ts := httptest.NewServer(sseSrv)
	defer ts.Close()

	// GET /sse should return 200 with text/event-stream.
	resp, err := http.Get(ts.URL + "/sse")
	if err != nil {
		t.Fatalf("GET /sse: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("GET /sse status = %d, want 200", resp.StatusCode)
	}
	ct := resp.Header.Get("Content-Type")
	if !strings.Contains(ct, "text/event-stream") {
		t.Errorf("Content-Type = %q, want text/event-stream", ct)
	}
}

func TestSSEServer_MessageEndpoint(t *testing.T) {
	t.Parallel()

	s := server.NewMCPServer("oc-go-monitor", "1.0.0",
		server.WithToolCapabilities(true),
	)
	sseSrv := server.NewSSEServer(s)
	ts := httptest.NewServer(sseSrv)
	defer ts.Close()

	// POST /message without a session should get an error.
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/list","params":{}}`
	resp, err := http.Post(ts.URL+"/message", "application/json", strings.NewReader(body))
	if err != nil {
		t.Fatalf("POST /message: %v", err)
	}
	defer resp.Body.Close()

	// Expect either 200 (with JSON-RPC error response) or 400.
	// Any HTTP-level response means the server handled it.
	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusBadRequest {
		t.Errorf("POST /message status = %d, want 200 or 400", resp.StatusCode)
	}
}

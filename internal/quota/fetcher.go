package quota

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// defaultBaseURL is the OpenCode usage API endpoint.
const defaultBaseURL = "https://console.opencode.ai"

// Fetcher implements QuotaProvider by calling the OpenCode JSON API.
type Fetcher struct {
	authCookie string
	baseURL    string
	client     *http.Client
}

// FetcherOption configures a Fetcher.
type FetcherOption func(*Fetcher)

// WithBaseURL overrides the default API base URL.
// Used for testing with httptest.Server.
func WithBaseURL(url string) FetcherOption {
	return func(f *Fetcher) {
		f.baseURL = url
	}
}

// WithHTTPClient overrides the default HTTP client.
func WithHTTPClient(client *http.Client) FetcherOption {
	return func(f *Fetcher) {
		f.client = client
	}
}

// NewFetcher creates a new Fetcher that authenticates with the given auth cookie.
func NewFetcher(authCookie string, opts ...FetcherOption) *Fetcher {
	f := &Fetcher{
		authCookie: authCookie,
		baseURL:    defaultBaseURL,
		client:     http.DefaultClient,
	}
	for _, opt := range opts {
		opt(f)
	}
	return f
}

// apiResponse is the JSON structure returned by the OpenCode usage API.
type apiResponse struct {
	Rolling windowJSON `json:"rolling"`
	Weekly  windowJSON `json:"weekly"`
	Monthly windowJSON `json:"monthly"`
}

type windowJSON struct {
	UsagePercent float64 `json:"usage_percent"`
	LimitDollars float64 `json:"limit_dollars"`
	UsedDollars  float64 `json:"used_dollars"`
	ResetsInSec  float64 `json:"resets_in_seconds"`
}

func (a apiResponse) toSnapshot() QuotaSnapshot {
	now := time.Now()
	return QuotaSnapshot{
		Rolling:   a.Rolling.toWindow(),
		Weekly:    a.Weekly.toWindow(),
		Monthly:   a.Monthly.toWindow(),
		FetchedAt: now,
	}
}

func (w windowJSON) toWindow() QuotaWindow {
	return QuotaWindow{
		UsagePercent: w.UsagePercent,
		LimitDollars: w.LimitDollars,
		UsedDollars:  w.UsedDollars,
		ResetsIn:     time.Duration(w.ResetsInSec * float64(time.Second)),
	}
}

// usageAPIPath is the path for the usage endpoint.
const usageAPIPath = "/zen/go/v1/usage"

// FetchUsage calls the OpenCode API and returns a parsed QuotaSnapshot.
func (f *Fetcher) FetchUsage(ctx context.Context) (QuotaSnapshot, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.baseURL+usageAPIPath, nil)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("creating request: %w", err)
	}

	if f.authCookie != "" {
		req.Header.Set("Cookie", "auth="+f.authCookie)
	}

	resp, err := f.client.Do(req)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return QuotaSnapshot{}, fmt.Errorf("API returned HTTP %d", resp.StatusCode)
	}

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("reading response body: %w", err)
	}

	var apiResp apiResponse
	if err := json.Unmarshal(raw, &apiResp); err != nil {
		return QuotaSnapshot{}, fmt.Errorf("parsing JSON response: %w", err)
	}

	return apiResp.toSnapshot(), nil
}

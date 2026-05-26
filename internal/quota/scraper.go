package quota

import (
	"context"
	"fmt"
	"io"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/net/html"
)

// defaultScraperBaseURL is the default base URL for scraping quota pages.
const defaultScraperBaseURL = "https://opencode.ai"

// Scraper implements QuotaProvider by parsing HTML pages from the OpenCode workspace.
type Scraper struct {
	workspaceID string
	baseURL     string
	client      *http.Client
}

// ScraperOption configures a Scraper.
type ScraperOption func(*Scraper)

// WithScraperBaseURL overrides the default base URL for testing.
func WithScraperBaseURL(url string) ScraperOption {
	return func(s *Scraper) {
		s.baseURL = url
	}
}

// WithScraperHTTPClient overrides the default HTTP client.
func WithScraperHTTPClient(client *http.Client) ScraperOption {
	return func(s *Scraper) {
		s.client = client
	}
}

// NewScraper creates a new Scraper for the given workspace.
func NewScraper(workspaceID string, opts ...ScraperOption) *Scraper {
	s := &Scraper{
		workspaceID: workspaceID,
		baseURL:     defaultScraperBaseURL,
		client:      http.DefaultClient,
	}
	for _, opt := range opts {
		opt(s)
	}
	return s
}

func (s *Scraper) workspacePath() string {
	return "/workspace/" + s.workspaceID + "/go"
}

// FetchUsage fetches the quota page and parses the HTML to extract quota data.
func (s *Scraper) FetchUsage(ctx context.Context) (QuotaSnapshot, error) {
	url := s.baseURL + s.workspacePath()
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("scraper: creating request: %w", err)
	}

	resp, err := s.client.Do(req)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("scraper: http request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return QuotaSnapshot{}, fmt.Errorf("scraper: HTTP %d", resp.StatusCode)
	}

	snapshot, err := parseQuotaHTML(resp.Body)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("scraper: %w", err)
	}
	snapshot.FetchedAt = time.Now()
	return snapshot, nil
}

// parseQuotaHTML parses the HTML page and extracts quota windows.
func parseQuotaHTML(r io.Reader) (QuotaSnapshot, error) {
	doc, err := html.Parse(r)
	if err != nil {
		return QuotaSnapshot{}, fmt.Errorf("parsing HTML: %w", err)
	}

	var snapshot QuotaSnapshot

	// Find all div[data-quota] elements.
	divs := findElementsByAttr(doc, "div", "data-quota")
	for _, div := range divs {
		windowType := getAttr(div, "data-quota")
		if windowType == "" {
			continue
		}

		window, err := parseWindowFromDiv(div)
		if err != nil {
			continue // skip malformed windows
		}

		switch windowType {
		case "rolling":
			snapshot.Rolling = window
		case "weekly":
			snapshot.Weekly = window
		case "monthly":
			snapshot.Monthly = window
		}
	}

	return snapshot, nil
}

// parseWindowFromDiv extracts a QuotaWindow from a div element.
func parseWindowFromDiv(div *html.Node) (QuotaWindow, error) {
	spans := findElementsByAttr(div, "span", "data-field")

	var w QuotaWindow
	var found bool

	for _, span := range spans {
		field := getAttr(span, "data-field")
		text := extractText(span)

		switch field {
		case "usage_percent":
			v, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return QuotaWindow{}, fmt.Errorf("bad usage_percent: %q", text)
			}
			w.UsagePercent = v
			found = true
		case "limit_dollars":
			v, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return QuotaWindow{}, fmt.Errorf("bad limit_dollars: %q", text)
			}
			w.LimitDollars = v
		case "used_dollars":
			v, err := strconv.ParseFloat(text, 64)
			if err != nil {
				return QuotaWindow{}, fmt.Errorf("bad used_dollars: %q", text)
			}
			w.UsedDollars = v
		case "resets_in":
			w.ResetsIn = parseDurationStr(text)
		}
	}

	if !found {
		return QuotaWindow{}, fmt.Errorf("no usage_percent found")
	}
	return w, nil
}

// parseDurationStr parses a duration string like "30m", "2h", "5d", "1w".
func parseDurationStr(s string) time.Duration {
	s = strings.TrimSpace(s)
	if s == "" {
		return 0
	}

	var multiplier time.Duration
	switch {
	case strings.HasSuffix(s, "w"):
		multiplier = 7 * 24 * time.Hour
		s = strings.TrimSuffix(s, "w")
	case strings.HasSuffix(s, "d"):
		multiplier = 24 * time.Hour
		s = strings.TrimSuffix(s, "d")
	case strings.HasSuffix(s, "h"):
		multiplier = time.Hour
		s = strings.TrimSuffix(s, "h")
	case strings.HasSuffix(s, "m"):
		multiplier = time.Minute
		s = strings.TrimSuffix(s, "m")
	case strings.HasSuffix(s, "s"):
		multiplier = time.Second
		s = strings.TrimSuffix(s, "s")
	default:
		// Assume seconds if no unit.
		multiplier = time.Second
	}

	n, err := strconv.ParseFloat(s, 64)
	if err != nil {
		return 0
	}
	return time.Duration(n * float64(multiplier))
}

// findElementsByAttr searches recursively for elements matching tag and attr key.
func findElementsByAttr(n *html.Node, tag, attrKey string) []*html.Node {
	var result []*html.Node
	if n.Type == html.ElementNode && n.Data == tag {
		if getAttr(n, attrKey) != "" {
			result = append(result, n)
		}
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		result = append(result, findElementsByAttr(c, tag, attrKey)...)
	}
	return result
}

// getAttr returns the value of an attribute on a node.
func getAttr(n *html.Node, key string) string {
	for _, attr := range n.Attr {
		if attr.Key == key {
			return attr.Val
		}
	}
	return ""
}

// extractText returns the concatenated text content of an element.
func extractText(n *html.Node) string {
	var sb strings.Builder
	var walk func(*html.Node)
	walk = func(node *html.Node) {
		if node.Type == html.TextNode {
			sb.WriteString(strings.TrimSpace(node.Data))
		}
		for c := node.FirstChild; c != nil; c = c.NextSibling {
			walk(c)
		}
	}
	walk(n)
	return sb.String()
}

// compile-time check: *Scraper implements QuotaProvider.
var _ QuotaProvider = (*Scraper)(nil)

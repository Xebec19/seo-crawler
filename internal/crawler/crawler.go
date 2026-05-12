package crawler

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// PageData contains the fetched page information
type PageData struct {
	URL         string
	HTML        string
	Doc         *goquery.Document
	LoadTime    float64
	StatusCode  int
	Headers     http.Header
	PageSize    int64
	FetchedAt   time.Time
}

// Crawler handles fetching and parsing web pages
type Crawler struct {
	client *http.Client
}

// New creates a new Crawler instance
func New() *Crawler {
	return &Crawler{
		client: &http.Client{
			Timeout: 30 * time.Second,
			CheckRedirect: func(req *http.Request, via []*http.Request) error {
				if len(via) >= 10 {
					return fmt.Errorf("too many redirects")
				}
				return nil
			},
		},
	}
}

// Fetch retrieves and parses a webpage
func (c *Crawler) Fetch(url string) (*PageData, error) {
	// Ensure URL has a scheme
	if !strings.HasPrefix(url, "http://") && !strings.HasPrefix(url, "https://") {
		url = "https://" + url
	}

	startTime := time.Now()

	// Make HTTP request
	resp, err := c.client.Get(url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch URL: %w", err)
	}
	defer resp.Body.Close()

	loadTime := time.Since(startTime).Seconds()

	// Read response body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	// Parse HTML
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(body)))
	if err != nil {
		return nil, fmt.Errorf("failed to parse HTML: %w", err)
	}

	pageData := &PageData{
		URL:        resp.Request.URL.String(), // Use final URL after redirects
		HTML:       string(body),
		Doc:        doc,
		LoadTime:   loadTime,
		StatusCode: resp.StatusCode,
		Headers:    resp.Header,
		PageSize:   int64(len(body)),
		FetchedAt:  time.Now(),
	}

	return pageData, nil
}

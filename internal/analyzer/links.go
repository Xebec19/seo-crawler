package analyzer

import (
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/Xebec19/seo-crawler/internal/models"
)

// AnalyzeLinks analyzes all links on the page
func AnalyzeLinks(doc *goquery.Document, baseURL string) models.LinkAnalysis {
	analysis := models.LinkAnalysis{
		Issues:      []models.Issue{},
		Score:       25,
		BrokenLinks: []string{},
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			return nil // Allow redirects
		},
	}

	// Parse base URL for comparison
	baseURLParsed, err := url.Parse(baseURL)
	if err != nil {
		return analysis
	}

	doc.Find("a[href]").Each(func(i int, s *goquery.Selection) {
		href, exists := s.Attr("href")
		if !exists || href == "" {
			return
		}

		analysis.TotalLinks++

		// Check anchor text
		anchorText := strings.TrimSpace(s.Text())
		if anchorText == "" {
			analysis.LinksWithoutAnchor++
		}

		// Resolve URL
		absoluteURL := resolveURL(baseURL, href)
		parsedURL, err := url.Parse(absoluteURL)
		if err != nil {
			return
		}

		// Skip non-HTTP(S) links
		if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
			return
		}

		// Check if internal or external
		if parsedURL.Host == baseURLParsed.Host {
			analysis.InternalLinks++
		} else {
			analysis.ExternalLinks++
		}

		// Check if relative or absolute
		if strings.HasPrefix(href, "http://") || strings.HasPrefix(href, "https://") {
			analysis.AbsoluteURLs++
		} else {
			analysis.RelativeURLs++
		}

		// Check for nofollow
		if rel, hasRel := s.Attr("rel"); hasRel {
			if strings.Contains(strings.ToLower(rel), "nofollow") {
				analysis.NoFollowLinks++
			}
		}

		// Check for target="_blank" without rel="noopener"
		if target, hasTarget := s.Attr("target"); hasTarget {
			if target == "_blank" {
				rel, hasRel := s.Attr("rel")
				if !hasRel || (!strings.Contains(strings.ToLower(rel), "noopener") &&
					!strings.Contains(strings.ToLower(rel), "noreferrer")) {
					analysis.UnsafeTargetBlank++
				}
			}
		}

		// Sample check first 10 links for broken status
		if i < 10 {
			checkLinkStatus(client, absoluteURL, &analysis)
		}
	})

	// Add issues based on findings
	if analysis.LinksWithoutAnchor > 0 {
		addLinkIssue(&analysis, "warning",
			strconv.Itoa(analysis.LinksWithoutAnchor)+" links without anchor text")
	}

	if len(analysis.BrokenLinks) > 0 {
		addLinkIssue(&analysis, "error",
			strconv.Itoa(len(analysis.BrokenLinks))+" broken links found (sampled)")
	}

	if analysis.UnsafeTargetBlank > 0 {
		addLinkIssue(&analysis, "warning",
			strconv.Itoa(analysis.UnsafeTargetBlank)+" links with target=\"_blank\" missing rel=\"noopener\"")
	}

	if analysis.InternalLinks == 0 && analysis.TotalLinks > 0 {
		addLinkIssue(&analysis, "warning", "No internal links found")
	}

	if analysis.TotalLinks == 0 {
		addLinkIssue(&analysis, "warning", "No links found on page")
	}

	// Ensure score doesn't go below 0
	if analysis.Score < 0 {
		analysis.Score = 0
	}

	return analysis
}

func checkLinkStatus(client *http.Client, linkURL string, analysis *models.LinkAnalysis) {
	resp, err := client.Head(linkURL)
	if err != nil {
		// Try GET if HEAD fails
		resp, err = client.Get(linkURL)
		if err != nil {
			// Don't mark as broken if we can't reach it (might be timeout, etc.)
			return
		}
		defer resp.Body.Close()
	} else {
		defer resp.Body.Close()
	}

	// Check if broken
	if resp.StatusCode >= 400 {
		analysis.BrokenLinks = append(analysis.BrokenLinks, linkURL)
	}
}

func addLinkIssue(analysis *models.LinkAnalysis, severity, message string) {
	analysis.Issues = append(analysis.Issues, models.Issue{
		Severity:   severity,
		Category:   "Links",
		Message:    message,
		Suggestion: getLinkSuggestion(message),
	})

	// Deduct points
	switch severity {
	case "error":
		analysis.Score -= 3
	case "warning":
		analysis.Score -= 1
	case "info":
		// Don't deduct for info
	}
}

func getLinkSuggestion(message string) string {
	if strings.Contains(message, "without anchor text") {
		return "Add descriptive anchor text to links for better SEO and accessibility"
	}
	if strings.Contains(message, "broken links") {
		return "Fix or remove broken links to improve user experience and SEO"
	}
	if strings.Contains(message, "target=\"_blank\" missing rel=\"noopener\"") {
		return "Add rel=\"noopener noreferrer\" to links with target=\"_blank\" for security"
	}
	if strings.Contains(message, "No internal links") {
		return "Add internal links to help search engines discover and understand your site structure"
	}
	if strings.Contains(message, "No links found") {
		return "Add relevant links to improve navigation and SEO"
	}

	return "Review and fix link issues"
}

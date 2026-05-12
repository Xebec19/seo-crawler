package analyzer

import (
	"net/http"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/Xebec19/seo-crawler/internal/models"
)

// AnalyzePerformance analyzes performance-related aspects
func AnalyzePerformance(doc *goquery.Document, loadTime float64, pageSize int64, headers http.Header, pageURL string) models.PerformanceAnalysis {
	analysis := models.PerformanceAnalysis{
		Issues:   []models.Issue{},
		Score:    25,
		LoadTime: loadTime,
		PageSize: pageSize,
	}

	// Check HTTPS
	analysis.IsHTTPS = strings.HasPrefix(pageURL, "https://")
	if !analysis.IsHTTPS {
		addPerfIssue(&analysis, "error", "Page is not served over HTTPS")
	}

	// Check compression
	encoding := headers.Get("Content-Encoding")
	if encoding != "" {
		analysis.HasCompression = true
		analysis.CompressionType = encoding
	} else {
		addPerfIssue(&analysis, "warning", "No text compression detected (gzip/brotli)")
	}

	// Check caching
	cacheControl := headers.Get("Cache-Control")
	analysis.CacheControl = cacheControl
	if cacheControl != "" {
		analysis.HasCaching = true
	} else {
		expires := headers.Get("Expires")
		if expires != "" {
			analysis.HasCaching = true
		} else {
			addPerfIssue(&analysis, "warning", "No caching headers found")
		}
	}

	// Check load time
	if loadTime > 3.0 {
		addPerfIssue(&analysis, "error", "Page load time is slow (>3 seconds): "+formatDuration(loadTime))
	} else if loadTime > 1.5 {
		addPerfIssue(&analysis, "warning", "Page load time could be improved (>1.5 seconds): "+formatDuration(loadTime))
	}

	// Check page size
	if pageSize > 2000000 { // 2MB
		addPerfIssue(&analysis, "warning", "Page size is large (>2MB): "+formatBytes(pageSize))
	} else if pageSize > 5000000 { // 5MB
		addPerfIssue(&analysis, "error", "Page size is very large (>5MB): "+formatBytes(pageSize))
	}

	// Count inline resources
	analysis.InlineResources = countInlineResources(doc)

	// Check minification
	analysis.HasMinifiedCSS = checkMinification(doc, "style")
	analysis.HasMinifiedJS = checkMinification(doc, "script")

	if !analysis.HasMinifiedCSS && doc.Find("style").Length() > 0 {
		addPerfIssue(&analysis, "info", "Inline CSS appears to be not minified")
	}

	if !analysis.HasMinifiedJS && doc.Find("script").Length() > 0 {
		addPerfIssue(&analysis, "info", "Inline JavaScript appears to be not minified")
	}

	// Ensure score doesn't go below 0
	if analysis.Score < 0 {
		analysis.Score = 0
	}

	return analysis
}

func countInlineResources(doc *goquery.Document) int {
	count := 0

	// Count inline styles
	count += doc.Find("style").Length()

	// Count inline scripts
	doc.Find("script").Each(func(i int, s *goquery.Selection) {
		// Only count if no src attribute (inline)
		if _, hasSrc := s.Attr("src"); !hasSrc {
			count++
		}
	})

	// Count external stylesheets
	count += doc.Find("link[rel='stylesheet']").Length()

	// Count external scripts
	count += doc.Find("script[src]").Length()

	// Count images
	count += doc.Find("img[src]").Length()

	return count
}

func checkMinification(doc *goquery.Document, tag string) bool {
	// Simple heuristic: minified code typically has long lines
	// and fewer newlines relative to content length
	hasMinified := false

	doc.Find(tag).Each(func(i int, s *goquery.Selection) {
		content := s.Text()
		if len(content) == 0 {
			return
		}

		// Count newlines
		newlines := strings.Count(content, "\n")
		avgLineLength := len(content) / max(newlines, 1)

		// If average line length is > 200 chars, likely minified
		if avgLineLength > 200 {
			hasMinified = true
		}
	})

	return hasMinified
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func formatDuration(seconds float64) string {
	return strconv.FormatFloat(seconds, 'f', 2, 64) + "s"
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return strconv.FormatInt(bytes, 10) + " B"
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return strconv.FormatFloat(float64(bytes)/float64(div), 'f', 1, 64) + " " + "KMGTPE"[exp:exp+1] + "B"
}

func addPerfIssue(analysis *models.PerformanceAnalysis, severity, message string) {
	analysis.Issues = append(analysis.Issues, models.Issue{
		Severity:   severity,
		Category:   "Performance",
		Message:    message,
		Suggestion: getPerfSuggestion(message),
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

func getPerfSuggestion(message string) string {
	if strings.Contains(message, "not served over HTTPS") {
		return "Enable HTTPS to secure your site and improve SEO rankings"
	}
	if strings.Contains(message, "No text compression") {
		return "Enable gzip or brotli compression on your server to reduce page size"
	}
	if strings.Contains(message, "No caching headers") {
		return "Add Cache-Control headers to enable browser caching"
	}
	if strings.Contains(message, "load time is slow") {
		return "Optimize server response time, reduce file sizes, and minimize HTTP requests"
	}
	if strings.Contains(message, "load time could be improved") {
		return "Consider optimizing images, minifying resources, and using a CDN"
	}
	if strings.Contains(message, "Page size is large") || strings.Contains(message, "Page size is very large") {
		return "Compress images, minify CSS/JS, and remove unused resources"
	}
	if strings.Contains(message, "not minified") {
		return "Minify CSS and JavaScript to reduce file size and improve load times"
	}

	return "Optimize performance"
}

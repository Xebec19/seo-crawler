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

// AnalyzeImages analyzes all images on the page
func AnalyzeImages(doc *goquery.Document, baseURL string) models.ImageAnalysis {
	analysis := models.ImageAnalysis{
		Issues:        []models.Issue{},
		Score:         25,
		LargeImages:   []string{},
		BrokenImages:  []string{},
	}

	client := &http.Client{
		Timeout: 5 * time.Second,
	}

	doc.Find("img").Each(func(i int, s *goquery.Selection) {
		analysis.TotalImages++

		// Check alt text
		alt, hasAlt := s.Attr("alt")
		if !hasAlt {
			analysis.ImagesWithoutAlt++
		} else if strings.TrimSpace(alt) == "" {
			analysis.ImagesWithEmptyAlt++
		}

		// Check for srcset (responsive images)
		if _, hasSrcset := s.Attr("srcset"); hasSrcset {
			analysis.ResponsiveImageCount++
		}

		// Check image source
		src, hasSrc := s.Attr("src")
		if !hasSrc {
			return
		}

		// Resolve relative URLs
		absoluteURL := resolveURL(baseURL, src)

		// Check if modern format (webp, avif)
		if strings.HasSuffix(strings.ToLower(absoluteURL), ".webp") ||
			strings.HasSuffix(strings.ToLower(absoluteURL), ".avif") {
			analysis.ModernFormatCount++
		}

		// Sample check for first 10 images for performance
		if i < 10 {
			checkImageStatus(client, absoluteURL, &analysis)
		}
	})

	// Add issues based on findings
	if analysis.ImagesWithoutAlt > 0 {
		addImageIssue(&analysis, "error",
			strconv.Itoa(analysis.ImagesWithoutAlt)+" images missing alt text")
	}

	if analysis.ImagesWithEmptyAlt > 0 {
		addImageIssue(&analysis, "warning",
			strconv.Itoa(analysis.ImagesWithEmptyAlt)+" images have empty alt text")
	}

	if len(analysis.BrokenImages) > 0 {
		addImageIssue(&analysis, "error",
			strconv.Itoa(len(analysis.BrokenImages))+" broken images found")
	}

	if len(analysis.LargeImages) > 0 {
		addImageIssue(&analysis, "warning",
			strconv.Itoa(len(analysis.LargeImages))+" large images found (>500KB)")
	}

	modernRatio := 0.0
	if analysis.TotalImages > 0 {
		modernRatio = float64(analysis.ModernFormatCount) / float64(analysis.TotalImages)
	}

	if modernRatio < 0.3 && analysis.TotalImages > 0 {
		addImageIssue(&analysis, "info",
			"Consider using modern image formats (WebP, AVIF) for better performance")
	}

	if analysis.ResponsiveImageCount == 0 && analysis.TotalImages > 0 {
		addImageIssue(&analysis, "info",
			"No responsive images found (consider using srcset attribute)")
	}

	// Ensure score doesn't go below 0
	if analysis.Score < 0 {
		analysis.Score = 0
	}

	return analysis
}

func checkImageStatus(client *http.Client, imageURL string, analysis *models.ImageAnalysis) {
	// Skip data URLs
	if strings.HasPrefix(imageURL, "data:") {
		return
	}

	resp, err := client.Head(imageURL)
	if err != nil {
		// Try GET if HEAD fails
		resp, err = client.Get(imageURL)
		if err != nil {
			return
		}
		defer resp.Body.Close()
	} else {
		defer resp.Body.Close()
	}

	// Check if broken
	if resp.StatusCode >= 400 {
		analysis.BrokenImages = append(analysis.BrokenImages, imageURL)
		return
	}

	// Check size
	if contentLength := resp.Header.Get("Content-Length"); contentLength != "" {
		if size, err := strconv.ParseInt(contentLength, 10, 64); err == nil {
			if size > 500000 { // 500KB
				analysis.LargeImages = append(analysis.LargeImages, imageURL)
			}
		}
	}
}

func resolveURL(baseURL, href string) string {
	// Parse base URL
	base, err := url.Parse(baseURL)
	if err != nil {
		return href
	}

	// Parse href
	ref, err := url.Parse(href)
	if err != nil {
		return href
	}

	// Resolve
	return base.ResolveReference(ref).String()
}

func addImageIssue(analysis *models.ImageAnalysis, severity, message string) {
	analysis.Issues = append(analysis.Issues, models.Issue{
		Severity:   severity,
		Category:   "Images & Media",
		Message:    message,
		Suggestion: getImageSuggestion(message),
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

func getImageSuggestion(message string) string {
	if strings.Contains(message, "missing alt text") {
		return "Add descriptive alt text to all images for accessibility and SEO"
	}
	if strings.Contains(message, "empty alt text") {
		return "Provide meaningful alt text describing the image content"
	}
	if strings.Contains(message, "broken images") {
		return "Fix broken image links or remove references to missing images"
	}
	if strings.Contains(message, "large images") {
		return "Compress images or use modern formats to reduce file size"
	}
	if strings.Contains(message, "modern image formats") {
		return "Convert images to WebP or AVIF format for better compression"
	}
	if strings.Contains(message, "responsive images") {
		return "Use srcset attribute to serve appropriately sized images for different devices"
	}

	return "Review and optimize images"
}

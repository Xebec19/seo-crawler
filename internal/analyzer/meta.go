package analyzer

import (
	"strings"

	"github.com/PuerkitoBio/goquery"
	"github.com/Xebec19/seo-crawler/internal/models"
)

// AnalyzeMeta analyzes meta tags and on-page SEO elements
func AnalyzeMeta(doc *goquery.Document) models.MetaAnalysis {
	analysis := models.MetaAnalysis{
		Issues: []models.Issue{},
		Score:  25, // Start with perfect score
	}

	// Title
	analysis.Title = checkTitle(doc, &analysis)

	// Meta description
	analysis.Description = checkDescription(doc, &analysis)

	// Headings
	analysis.Headings = checkHeadings(doc, &analysis)

	// Charset
	analysis.Charset = checkCharset(doc, &analysis)

	// Viewport
	analysis.HasViewport = checkViewport(doc, &analysis)

	// Language
	analysis.Language = checkLanguage(doc, &analysis)

	// Canonical
	analysis.Canonical = checkCanonical(doc, &analysis)

	// Robots
	analysis.RobotsTag = checkRobots(doc, &analysis)

	// Open Graph
	analysis.OpenGraph = checkOpenGraph(doc, &analysis)

	// Twitter Card
	analysis.TwitterCard = checkTwitterCard(doc, &analysis)

	// Ensure score doesn't go below 0
	if analysis.Score < 0 {
		analysis.Score = 0
	}

	return analysis
}

func checkTitle(doc *goquery.Document, analysis *models.MetaAnalysis) models.TitleCheck {
	title := doc.Find("title").First().Text()
	title = strings.TrimSpace(title)

	check := models.TitleCheck{
		Present: len(title) > 0,
		Content: title,
		Length:  len(title),
	}

	if !check.Present {
		addIssue(analysis, "error", "Title tag is missing")
	} else if check.Length < 30 {
		addIssue(analysis, "warning", "Title is too short (less than 30 characters)")
	} else if check.Length > 60 {
		addIssue(analysis, "warning", "Title is too long (more than 60 characters)")
	}

	return check
}

func checkDescription(doc *goquery.Document, analysis *models.MetaAnalysis) models.DescriptionCheck {
	description, exists := doc.Find("meta[name='description']").Attr("content")
	description = strings.TrimSpace(description)

	check := models.DescriptionCheck{
		Present: exists && len(description) > 0,
		Content: description,
		Length:  len(description),
	}

	if !check.Present {
		addIssue(analysis, "error", "Meta description is missing")
	} else if check.Length < 120 {
		addIssue(analysis, "warning", "Meta description is too short (less than 120 characters)")
	} else if check.Length > 160 {
		addIssue(analysis, "warning", "Meta description is too long (more than 160 characters)")
	}

	return check
}

func checkHeadings(doc *goquery.Document, analysis *models.MetaAnalysis) models.HeadingsCheck {
	check := models.HeadingsCheck{
		H1Text: []string{},
	}

	doc.Find("h1").Each(func(i int, s *goquery.Selection) {
		text := strings.TrimSpace(s.Text())
		check.H1Text = append(check.H1Text, text)
		check.H1Count++
		if text == "" {
			check.EmptyCount++
		}
	})

	check.H2Count = doc.Find("h2").Length()
	check.H3Count = doc.Find("h3").Length()
	check.H4Count = doc.Find("h4").Length()
	check.H5Count = doc.Find("h5").Length()
	check.H6Count = doc.Find("h6").Length()

	// Count empty headings
	doc.Find("h2, h3, h4, h5, h6").Each(func(i int, s *goquery.Selection) {
		if strings.TrimSpace(s.Text()) == "" {
			check.EmptyCount++
		}
	})

	if check.H1Count == 0 {
		addIssue(analysis, "error", "No H1 heading found")
	} else if check.H1Count > 1 {
		addIssue(analysis, "warning", "Multiple H1 headings found (should have only one)")
	}

	if check.EmptyCount > 0 {
		addIssue(analysis, "warning", "Found empty heading tags")
	}

	return check
}

func checkCharset(doc *goquery.Document, analysis *models.MetaAnalysis) string {
	charset := ""

	// Check for charset in meta tag
	doc.Find("meta").Each(func(i int, s *goquery.Selection) {
		if c, exists := s.Attr("charset"); exists {
			charset = c
			return
		}
		if httpEquiv, exists := s.Attr("http-equiv"); exists {
			if strings.ToLower(httpEquiv) == "content-type" {
				if content, exists := s.Attr("content"); exists {
					if strings.Contains(strings.ToLower(content), "charset") {
						parts := strings.Split(content, "charset=")
						if len(parts) > 1 {
							charset = strings.TrimSpace(parts[1])
						}
					}
				}
			}
		}
	})

	if charset == "" {
		addIssue(analysis, "warning", "Charset declaration not found")
	} else if !strings.EqualFold(charset, "utf-8") {
		addIssue(analysis, "info", "Charset is not UTF-8")
	}

	return charset
}

func checkViewport(doc *goquery.Document, analysis *models.MetaAnalysis) bool {
	hasViewport := doc.Find("meta[name='viewport']").Length() > 0

	if !hasViewport {
		addIssue(analysis, "warning", "Viewport meta tag is missing (important for mobile)")
	}

	return hasViewport
}

func checkLanguage(doc *goquery.Document, analysis *models.MetaAnalysis) string {
	lang, exists := doc.Find("html").Attr("lang")

	if !exists || lang == "" {
		addIssue(analysis, "warning", "HTML lang attribute is missing")
		return ""
	}

	return lang
}

func checkCanonical(doc *goquery.Document, analysis *models.MetaAnalysis) string {
	canonical, _ := doc.Find("link[rel='canonical']").Attr("href")

	if canonical == "" {
		addIssue(analysis, "info", "Canonical URL not specified")
	}

	return canonical
}

func checkRobots(doc *goquery.Document, analysis *models.MetaAnalysis) string {
	robots, exists := doc.Find("meta[name='robots']").Attr("content")

	if exists && (strings.Contains(strings.ToLower(robots), "noindex") ||
		strings.Contains(strings.ToLower(robots), "nofollow")) {
		addIssue(analysis, "warning", "Page has restrictive robots meta tag: "+robots)
	}

	return robots
}

func checkOpenGraph(doc *goquery.Document, analysis *models.MetaAnalysis) models.OpenGraphCheck {
	check := models.OpenGraphCheck{}

	doc.Find("meta[property^='og:']").Each(func(i int, s *goquery.Selection) {
		property, _ := s.Attr("property")
		content, _ := s.Attr("content")

		switch property {
		case "og:title":
			check.HasOGTitle = true
			check.OGTitle = content
		case "og:description":
			check.HasOGDescription = true
			check.OGDescription = content
		case "og:image":
			check.HasOGImage = true
			check.OGImage = content
		}
	})

	if !check.HasOGTitle {
		addIssue(analysis, "info", "Open Graph title (og:title) is missing")
	}
	if !check.HasOGDescription {
		addIssue(analysis, "info", "Open Graph description (og:description) is missing")
	}
	if !check.HasOGImage {
		addIssue(analysis, "info", "Open Graph image (og:image) is missing")
	}

	return check
}

func checkTwitterCard(doc *goquery.Document, analysis *models.MetaAnalysis) models.TwitterCardCheck {
	check := models.TwitterCardCheck{}

	doc.Find("meta[name^='twitter:']").Each(func(i int, s *goquery.Selection) {
		name, _ := s.Attr("name")
		content, _ := s.Attr("content")

		switch name {
		case "twitter:card":
			check.HasCard = true
			check.CardType = content
		case "twitter:title":
			check.HasTitle = true
		case "twitter:description":
			check.HasDescription = true
		case "twitter:image":
			check.HasImage = true
		}
	})

	if !check.HasCard {
		addIssue(analysis, "info", "Twitter Card tags are missing")
	}

	return check
}

func addIssue(analysis *models.MetaAnalysis, severity, message string) {
	analysis.Issues = append(analysis.Issues, models.Issue{
		Severity:   severity,
		Category:   "Meta & On-Page SEO",
		Message:    message,
		Suggestion: getSuggestion(severity, message),
	})

	// Deduct points based on severity
	switch severity {
	case "error":
		analysis.Score -= 3
	case "warning":
		analysis.Score -= 1
	case "info":
		analysis.Score -= 0 // Changed from 0.5 to avoid float, we'll handle differently
	}
}

func getSuggestion(severity, message string) string {
	suggestions := map[string]string{
		"Title tag is missing":                              "Add a unique, descriptive title tag (30-60 characters)",
		"Title is too short (less than 30 characters)":     "Expand your title to include more descriptive keywords",
		"Title is too long (more than 60 characters)":      "Shorten your title to prevent truncation in search results",
		"Meta description is missing":                       "Add a compelling meta description (120-160 characters)",
		"Meta description is too short (less than 120 characters)": "Expand your meta description to better describe the page",
		"Meta description is too long (more than 160 characters)":  "Shorten your meta description to prevent truncation",
		"No H1 heading found":                              "Add a single H1 heading that describes the main topic",
		"Multiple H1 headings found (should have only one)": "Use only one H1 tag per page for better SEO",
		"Viewport meta tag is missing (important for mobile)": "Add <meta name=\"viewport\" content=\"width=device-width, initial-scale=1\">",
		"HTML lang attribute is missing":                   "Add lang attribute to html tag (e.g., <html lang=\"en\">)",
	}

	if suggestion, ok := suggestions[message]; ok {
		return suggestion
	}

	return "Review and fix this issue"
}

package main

import (
	"fmt"
	"os"
	"time"

	"github.com/Xebec19/seo-crawler/internal/analyzer"
	"github.com/Xebec19/seo-crawler/internal/crawler"
	"github.com/Xebec19/seo-crawler/internal/models"
	"github.com/Xebec19/seo-crawler/internal/reporter"
)

func main() {
	// Check arguments
	if len(os.Args) < 2 {
		fmt.Println("Usage: seo-crawler <URL>")
		fmt.Println("\nExample:")
		fmt.Println("  seo-crawler https://example.com")
		fmt.Println("  seo-crawler example.com")
		os.Exit(1)
	}

	url := os.Args[1]

	// Validate URL
	if url == "" {
		fmt.Println("Error: URL cannot be empty")
		os.Exit(1)
	}

	fmt.Printf("Analyzing %s...\n\n", url)

	// Initialize crawler
	c := crawler.New()

	// Fetch page
	fmt.Println("⏳ Fetching page...")
	pageData, err := c.Fetch(url)
	if err != nil {
		fmt.Printf("Error fetching page: %v\n", err)
		os.Exit(1)
	}

	if pageData.StatusCode >= 400 {
		fmt.Printf("Warning: HTTP status code %d\n", pageData.StatusCode)
	}

	fmt.Printf("✓ Page fetched (%.2fs, %s)\n\n", pageData.LoadTime, formatBytes(pageData.PageSize))

	// Run analyses
	fmt.Println("⏳ Analyzing meta tags...")
	metaAnalysis := analyzer.AnalyzeMeta(pageData.Doc)
	fmt.Printf("✓ Meta analysis complete (Score: %d/25)\n\n", metaAnalysis.Score)

	fmt.Println("⏳ Analyzing images...")
	imageAnalysis := analyzer.AnalyzeImages(pageData.Doc, pageData.URL)
	fmt.Printf("✓ Image analysis complete (Score: %d/25)\n\n", imageAnalysis.Score)

	fmt.Println("⏳ Analyzing links...")
	linkAnalysis := analyzer.AnalyzeLinks(pageData.Doc, pageData.URL)
	fmt.Printf("✓ Link analysis complete (Score: %d/25)\n\n", linkAnalysis.Score)

	fmt.Println("⏳ Analyzing performance...")
	perfAnalysis := analyzer.AnalyzePerformance(
		pageData.Doc,
		pageData.LoadTime,
		pageData.PageSize,
		pageData.Headers,
		pageData.URL,
	)
	fmt.Printf("✓ Performance analysis complete (Score: %d/25)\n\n", perfAnalysis.Score)

	// Create report
	report := &models.SEOReport{
		URL:                 pageData.URL,
		AnalyzedAt:          time.Now(),
		MetaAnalysis:        metaAnalysis,
		ImageAnalysis:       imageAnalysis,
		LinkAnalysis:        linkAnalysis,
		PerformanceAnalysis: perfAnalysis,
	}

	// Generate HTML report
	fmt.Println("⏳ Generating HTML report...")
	reportGen, err := reporter.New()
	if err != nil {
		fmt.Printf("Error creating report generator: %v\n", err)
		os.Exit(1)
	}

	filename, err := reportGen.Generate(report)
	if err != nil {
		fmt.Printf("Error generating report: %v\n", err)
		os.Exit(1)
	}

	// Print summary
	overallScore := metaAnalysis.Score + imageAnalysis.Score + linkAnalysis.Score + perfAnalysis.Score
	fmt.Printf("✓ Report generated: %s\n\n", filename)
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("  Overall Score: %d/100\n", overallScore)
	fmt.Println("═══════════════════════════════════════")
	fmt.Printf("  Meta & On-Page: %d/25\n", metaAnalysis.Score)
	fmt.Printf("  Images & Media: %d/25\n", imageAnalysis.Score)
	fmt.Printf("  Links:          %d/25\n", linkAnalysis.Score)
	fmt.Printf("  Performance:    %d/25\n", perfAnalysis.Score)
	fmt.Println("═══════════════════════════════════════")

	// Count issues by severity
	totalErrors := 0
	totalWarnings := 0
	totalInfo := 0

	for _, issue := range metaAnalysis.Issues {
		switch issue.Severity {
		case "error":
			totalErrors++
		case "warning":
			totalWarnings++
		case "info":
			totalInfo++
		}
	}

	for _, issue := range imageAnalysis.Issues {
		switch issue.Severity {
		case "error":
			totalErrors++
		case "warning":
			totalWarnings++
		case "info":
			totalInfo++
		}
	}

	for _, issue := range linkAnalysis.Issues {
		switch issue.Severity {
		case "error":
			totalErrors++
		case "warning":
			totalWarnings++
		case "info":
			totalInfo++
		}
	}

	for _, issue := range perfAnalysis.Issues {
		switch issue.Severity {
		case "error":
			totalErrors++
		case "warning":
			totalWarnings++
		case "info":
			totalInfo++
		}
	}

	fmt.Printf("\n  Issues: %d errors, %d warnings, %d info\n\n", totalErrors, totalWarnings, totalInfo)
	fmt.Printf("Open %s in your browser to view the full report.\n", filename)
}

func formatBytes(bytes int64) string {
	const unit = 1024
	if bytes < unit {
		return fmt.Sprintf("%d B", bytes)
	}
	div, exp := int64(unit), 0
	for n := bytes / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}
	return fmt.Sprintf("%.1f %cB", float64(bytes)/float64(div), "KMGTPE"[exp])
}

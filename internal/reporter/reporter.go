package reporter

import (
	"embed"
	"fmt"
	"html/template"
	"os"
	"time"

	"github.com/Xebec19/seo-crawler/internal/models"
)

//go:embed templates/*
var templatesFS embed.FS

// Generator handles report generation
type Generator struct {
	template *template.Template
}

// New creates a new report generator
func New() (*Generator, error) {
	// Create template with helper functions
	funcMap := template.FuncMap{
		"add": func(a, b, c, d, e, f int) int {
			return a + b + c + d + e + f
		},
		"formatBytes": func(bytes int64) string {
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
		},
	}

	tmpl, err := template.New("report.html").Funcs(funcMap).ParseFS(templatesFS, "templates/report.html")
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %w", err)
	}

	return &Generator{
		template: tmpl,
	}, nil
}

// Generate creates an HTML report and saves it to a file
func (g *Generator) Generate(report *models.SEOReport) (string, error) {
	// Calculate overall score
	report.OverallScore = report.MetaAnalysis.Score +
		report.ImageAnalysis.Score +
		report.LinkAnalysis.Score +
		report.PerformanceAnalysis.Score

	// Generate filename with timestamp
	timestamp := time.Now().Format("2006-01-02-150405")
	filename := fmt.Sprintf("seo-report-%s.html", timestamp)

	// Create file
	file, err := os.Create(filename)
	if err != nil {
		return "", fmt.Errorf("failed to create report file: %w", err)
	}
	defer file.Close()

	// Execute template
	if err := g.template.Execute(file, report); err != nil {
		return "", fmt.Errorf("failed to execute template: %w", err)
	}

	return filename, nil
}

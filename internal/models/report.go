package models

import "time"

// SEOReport is the main report structure
type SEOReport struct {
	URL                 string
	AnalyzedAt          time.Time
	OverallScore        int
	MetaAnalysis        MetaAnalysis
	ImageAnalysis       ImageAnalysis
	LinkAnalysis        LinkAnalysis
	PerformanceAnalysis PerformanceAnalysis
}

// Issue represents a single SEO issue
type Issue struct {
	Severity   string // "error", "warning", "info"
	Category   string
	Message    string
	Suggestion string
}

// MetaAnalysis holds meta tags and on-page SEO analysis
type MetaAnalysis struct {
	Title       TitleCheck
	Description DescriptionCheck
	Headings    HeadingsCheck
	OpenGraph   OpenGraphCheck
	TwitterCard TwitterCardCheck
	Charset     string
	HasViewport bool
	Language    string
	Canonical   string
	RobotsTag   string
	Issues      []Issue
	Score       int
}

type TitleCheck struct {
	Present bool
	Content string
	Length  int
}

type DescriptionCheck struct {
	Present bool
	Content string
	Length  int
}

type HeadingsCheck struct {
	H1Count    int
	H1Text     []string
	H2Count    int
	H3Count    int
	H4Count    int
	H5Count    int
	H6Count    int
	EmptyCount int
}

type OpenGraphCheck struct {
	HasOGTitle       bool
	HasOGDescription bool
	HasOGImage       bool
	OGTitle          string
	OGDescription    string
	OGImage          string
}

type TwitterCardCheck struct {
	HasCard        bool
	HasTitle       bool
	HasDescription bool
	HasImage       bool
	CardType       string
}

// ImageAnalysis holds image-related checks
type ImageAnalysis struct {
	TotalImages          int
	ImagesWithoutAlt     int
	ImagesWithEmptyAlt   int
	LargeImages          []string
	BrokenImages         []string
	ModernFormatCount    int
	ResponsiveImageCount int
	Issues               []Issue
	Score                int
}

// LinkAnalysis holds link-related checks
type LinkAnalysis struct {
	TotalLinks           int
	InternalLinks        int
	ExternalLinks        int
	BrokenLinks          []string
	LinksWithoutAnchor   int
	NoFollowLinks        int
	UnsafeTargetBlank    int
	RelativeURLs         int
	AbsoluteURLs         int
	Issues               []Issue
	Score                int
}

// PerformanceAnalysis holds performance metrics
type PerformanceAnalysis struct {
	LoadTime          float64 // in seconds
	PageSize          int64   // in bytes
	IsHTTPS           bool
	HasCompression    bool
	HasCaching        bool
	CompressionType   string
	CacheControl      string
	InlineResources   int
	HasMinifiedCSS    bool
	HasMinifiedJS     bool
	Issues            []Issue
	Score             int
}

package opts

import "github.com/go-echarts/go-echarts/v2/types"

// MediaQuery matches the chart container's width and height in pixels and
// its aspect ratio (width divided by height). All supplied bounds must match.
type MediaQuery struct {
	MinWidth       types.Int   `json:"minWidth,omitempty"`
	MaxWidth       types.Int   `json:"maxWidth,omitempty"`
	MinHeight      types.Int   `json:"minHeight,omitempty"`
	MaxHeight      types.Int   `json:"maxHeight,omitempty"`
	MinAspectRatio types.Float `json:"minAspectRatio,omitempty"`
	MaxAspectRatio types.Float `json:"maxAspectRatio,omitempty"`
}

// Media overrides part of the chart configuration for a matching container.
// https://echarts.apache.org/en/tutorial.html#Responsive%20Mobile-End
type Media struct {
	// Omit Query for a fallback when no query matches. An empty query always matches.
	Query *MediaQuery `json:"query,omitempty"`

	// Option uses ECharts component names as keys. Values can be typed options
	// such as opts.Legend, or partial configurations such as a series override.
	Option map[string]interface{} `json:"option"`
}

package render_test

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestRenderFormatterEscapes(t *testing.T) {
	const formatter = `function(p){return "Item " + p.name.replace(/\d+/g, "");}`
	const title = `Sales "Q1" & Q2\West`
	bar := charts.NewBar()
	bar.SetGlobalOptions(
		charts.WithTitleOpts(opts.Title{Title: title}),
		charts.WithTooltipOpts(opts.Tooltip{Formatter: opts.FuncOpts(formatter)}),
	)
	snippet := bar.RenderSnippet()
	page := components.NewPage().AddCharts(bar)
	for name, output := range map[string]string{
		"chart":   string(bar.RenderContent()),
		"page":    string(page.RenderContent()),
		"snippet": snippet.Script,
	} {
		assert.Contains(t, output, `"formatter":`+formatter, name)
		assert.Contains(t, output, `"text":"Sales \"Q1\" & Q2\\West"`, name)
	}

	// The standalone option is JSON and keeps the formatter as a string.
	var option struct{ Tooltip struct{ Formatter string } }
	assert.NoError(t, json.Unmarshal([]byte(snippet.Option), &option))
	assert.Equal(t, formatter, option.Tooltip.Formatter)
}

package render_test

import (
	"bytes"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

const scriptAttributes = `{{define "script_attributes"}}{{with renderValue "nonce"}} nonce="{{.}}"{{end}}{{end}}`

func TestChartTemplateOptions(t *testing.T) {
	options := &opts.TemplateOptions{
		Overrides: []string{scriptAttributes},
		Data:      map[string]interface{}{"nonce": "first"},
	}
	bar := charts.NewBar()
	bar.SetGlobalOptions(charts.WithInitializationOpts(opts.Initialization{Templates: options}))
	bar.AddCustomizedJSAssets("extra.js")

	var output bytes.Buffer
	require.NoError(t, bar.Render(&output))
	assert.Equal(t, 3, strings.Count(output.String(), ` nonce="first"`))
	assert.Contains(t, output.String(), `<script src="extra.js" nonce="first">`)
	assert.Contains(t, output.String(), `<script type="text/javascript" nonce="first">`)

	options.Data["nonce"] = `a"&b`
	snippet := bar.RenderSnippet()
	assert.Contains(t, snippet.Script, ` nonce="a&#34;&amp;b"`)
	assert.NotContains(t, snippet.Element, "nonce")
	assert.NotContains(t, snippet.Option, "nonce")

	options.Data = nil
	withoutNonce := bar.RenderContent()
	bar.Templates = nil
	assert.Equal(t, bar.RenderContent(), withoutNonce)
	assert.Contains(t, string(withoutNonce), `<script type="text/javascript">`)
}

func TestPageTemplateOptions(t *testing.T) {
	bar := charts.NewBar()
	bar.Templates = &opts.TemplateOptions{
		Overrides: []string{scriptAttributes},
		Data:      map[string]interface{}{"nonce": "chart-only"},
	}
	page := components.NewPage().AddCharts(bar, charts.NewLine())
	page.Templates = &opts.TemplateOptions{
		Overrides: []string{scriptAttributes},
		Data:      map[string]interface{}{"nonce": "page-only"},
	}
	content := string(page.RenderContent())
	assert.Equal(t, 3, strings.Count(content, ` nonce="page-only"`))
	assert.NotContains(t, content, "chart-only")
	assert.Contains(t, bar.RenderSnippet().Script, ` nonce="chart-only"`)
	assert.NotContains(t, string(charts.NewBar().RenderContent()), "nonce=")
}

func TestTemplateOverrideOrder(t *testing.T) {
	bar := charts.NewBar()
	bar.Templates = &opts.TemplateOptions{
		Overrides: []string{
			`{{define "base_element"}}first{{end}}`,
			`{{define "base_element"}}<div id="{{.ChartID}}">{{renderValue "label"}}</div>{{end}}`,
		},
		Data: map[string]interface{}{"label": "A & B"},
	}
	want := `<div id="` + bar.ChartID + `">A &amp; B</div>`
	assert.Equal(t, want, strings.TrimSpace(bar.RenderSnippet().Element))
	assert.Contains(t, string(bar.RenderContent()), want)
}

func TestTemplateOverrideErrors(t *testing.T) {
	for _, override := range []string{
		`{{define "script_attributes"}}`,
		`{{define "script_attributes"}}{{.MissingField}}{{end}}`,
	} {
		options := &opts.TemplateOptions{Overrides: []string{override}}
		bar := charts.NewBar()
		bar.Templates = options
		page := components.NewPage().AddCharts(bar)
		page.Templates = options
		var output bytes.Buffer
		assert.Error(t, bar.Render(&output))
		assert.Error(t, page.Render(&output))
		assert.Empty(t, output.String())
	}
}

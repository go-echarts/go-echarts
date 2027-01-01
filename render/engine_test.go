package render_test

import (
	"strings"
	"testing"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestRenderFuncOpts(t *testing.T) {
	const fn = "function (p) { return p.value; }"
	chart := charts.NewLine()
	chart.SetGlobalOptions(charts.WithTooltipOpts(opts.Tooltip{Formatter: opts.FuncOpts(fn)}))
	snippet := chart.RenderSnippet()
	for name, got := range map[string]string{
		"chart":  string(chart.RenderContent()),
		"page":   string(components.NewPage().AddCharts(chart).RenderContent()),
		"script": snippet.Script,
	} {
		if !strings.Contains(got, `"formatter":`+fn) {
			t.Errorf("%s: expected unquoted formatter in %s", name, got)
		}
	}
	// The standalone option is JSON, so the function is still quoted.
	if !strings.Contains(snippet.Option, `"formatter":"`+fn+`"`) {
		t.Errorf("expected a string formatter in %s", snippet.Option)
	}
}

func BenchmarkRenderLine(b *testing.B) {
	data := make([]opts.LineData, 1000)
	for i := range data {
		data[i].Value = i
	}
	chart := charts.NewLine().AddSeries("values", data)
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		chart.RenderContent()
	}
}

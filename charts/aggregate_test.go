package charts

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestAggregateReturnedChart(t *testing.T) {
	line := NewLine().AddSeries("A", []opts.LineData{{Value: 1}})
	chartID := line.ChartID
	bar := NewBar().AddSeries("B", []opts.BarData{{Value: 2}})
	other := NewLine().AddSeries("C", []opts.LineData{{Value: 3}})

	line.Aggregate(func(current, next *RectChart) *RectChart {
		merged := NewLine().SetXAxis([]string{"Q1"})
		merged.MultiSeries = append(merged.MultiSeries, current.MultiSeries...)
		merged.MultiSeries = append(merged.MultiSeries, next.MultiSeries...)
		return &merged.RectChart
	}, bar, other)

	// Rendering must still use the receiver after aggregation.
	assert.Equal(t, chartID, line.ChartID)
	line.AddSeries("D", []opts.LineData{{Value: 4}})
	var option map[string]json.RawMessage
	if err := json.Unmarshal([]byte(line.RenderSnippet().Option), &option); err != nil {
		t.Fatal(err)
	}
	assert.JSONEq(t, `[{"data":["Q1"]}]`, string(option["xAxis"]))
	assert.JSONEq(t, `[
		{"name":"A","type":"line","data":[{"value":1}]},
		{"name":"B","type":"bar","data":[{"value":2}]},
		{"name":"C","type":"line","data":[{"value":3}]},
		{"name":"D","type":"line","data":[{"value":4}]}
	]`, string(option["series"]))
}

func TestAggregateReturnedInputOnPage(t *testing.T) {
	line := NewLine()
	line.SetGlobalOptions(WithInitializationOpts(opts.Initialization{ChartID: "cfg_val"}))
	renderer := line.Renderer
	bar := NewBar().SetXAxis([]string{"bar_x"}).AddSeries("B", []opts.BarData{{Value: 2}})
	bar.SetGlobalOptions(WithInitializationOpts(opts.Initialization{ChartID: "local_val"}))
	bar.CSSAssets.Add("local_val.css")

	line.Aggregate(func(_, next *RectChart) *RectChart { return next }, bar)

	assert.Equal(t, "cfg_val", line.ChartID)
	assert.Same(t, renderer, line.Renderer)
	assert.Equal(t, "local_val", bar.ChartID)
	assert.Equal(t, []string{"local_val.css"}, line.CSSAssets.Values)
	line.SetXAxis([]string{"line_x"})
	line.SetGlobalOptions(WithYAxisOpts(opts.YAxis{Name: "line_y"}))
	page := string(components.NewPage().AddCharts(line, bar).RenderContent())
	for _, id := range []string{"cfg_val", "local_val"} {
		assert.Equal(t, 1, strings.Count(page, `id="`+id+`"`), id)
		assert.Equal(t, 1, strings.Count(page, `getElementById('`+id+`')`), id)
	}
	for _, value := range []string{"line_x", "bar_x", "line_y", opts.EchartsJS, "local_val.css"} {
		assert.Equal(t, 1, strings.Count(page, value), value)
	}
}

func TestAggregateReturnedInputSeries(t *testing.T) {
	line := NewLine()
	bar := NewBar()
	// Both appends would write to the same slot if the series shared storage.
	bar.MultiSeries = make(MultiSeries, 0, 2)
	bar.AddSeries("B", []opts.BarData{{Value: 2}})
	line.Aggregate(func(_, next *RectChart) *RectChart { return next }, bar)

	line.SetSeriesOptions(func(s *SingleSeries) { s.Stack = "cfg_val" })
	line.AddSeries("D", []opts.LineData{{Value: 4}})
	bar.AddSeries("E", []opts.BarData{{Value: 5}})
	if !assert.Len(t, line.MultiSeries, 2) || !assert.Len(t, bar.MultiSeries, 2) {
		return
	}
	assert.Equal(t, "B", line.MultiSeries[0].Name)
	assert.Empty(t, bar.MultiSeries[0].Stack)
	assert.Equal(t, "D", line.MultiSeries[1].Name)
	assert.Equal(t, "E", bar.MultiSeries[1].Name)
}

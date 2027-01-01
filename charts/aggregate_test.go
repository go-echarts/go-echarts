package charts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestAggregateReturnedChart(t *testing.T) {
	line := NewLine().AddSeries("A", []opts.LineData{{Value: 1}})
	bar := NewBar().AddSeries("B", []opts.BarData{{Value: 2}})
	other := NewLine().AddSeries("C", []opts.LineData{{Value: 3}})

	line.Aggregate(func(current, next *RectChart) *RectChart {
		merged := NewLine().SetXAxis([]string{"Q1"})
		merged.MultiSeries = append(merged.MultiSeries, current.MultiSeries...)
		merged.MultiSeries = append(merged.MultiSeries, next.MultiSeries...)
		return &merged.RectChart
	}, bar, other)

	// Rendering must still use the receiver after aggregation.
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

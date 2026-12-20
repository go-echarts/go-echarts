package charts

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGraphAssetsBeforeRender(t *testing.T) {
	graph := NewGraph()
	assert.Equal(t, []string{"echarts.min.js"}, graph.JSAssets.Values)
}

func TestGraphAssetsAfterRender(t *testing.T) {
	graph := NewGraph()
	err := graph.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, graph.JSAssets.Values)
}

func TestWithGraphChartOpts(t *testing.T) {
	graph := NewGraph()
	graph.AddSeries("network", nil, nil, WithGraphChartOpts(opts.GraphChart{
		Animation: opts.Bool(false),
		Emphasis:  &opts.Emphasis{Focus: "adjacency"},
		LineStyle: &opts.LineStyle{Color: "source"},
	}))
	graph.Validate()

	var option struct {
		Series []map[string]interface{} `json:"series"`
	}
	require.NoError(t, json.Unmarshal([]byte(graph.JSONNotEscaped()), &option))
	require.Len(t, option.Series, 1)
	series := option.Series[0]
	assert.Equal(t, false, series["animation"])
	assert.Equal(t, map[string]interface{}{"focus": "adjacency"}, series["emphasis"])
	assert.Equal(t, map[string]interface{}{"color": "source"}, series["lineStyle"])
}

func TestWithGraphChartOptsPreservesSeriesOptions(t *testing.T) {
	graph := NewGraph()
	graph.AddSeries("network", nil, nil,
		WithSeriesAnimation(true),
		WithEmphasisOpts(opts.Emphasis{Focus: "self"}),
		WithLineStyleOpts(opts.LineStyle{Color: "target"}),
		WithGraphChartOpts(opts.GraphChart{Layout: "circular"}),
	)

	series := graph.MultiSeries[0]
	assert.Equal(t, opts.Bool(true), series.Animation)
	assert.Equal(t, &opts.Emphasis{Focus: "self"}, series.Emphasis)
	assert.Equal(t, &opts.LineStyle{Color: "target"}, series.LineStyle)
}

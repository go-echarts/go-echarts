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

func TestGraphZeroCoordinates(t *testing.T) {
	nodes := []opts.GraphNode{
		{Name: "origin", Category: 0},
		{Name: "vertical", Y: 30},
		{Name: "horizontal", X: 45},
	}
	graph := NewGraph()
	graph.AddSeries("manual", nodes, nil, WithGraphChartOpts(opts.GraphChart{Layout: "none"}))
	graph.AddSeries("automatic", nodes, nil)
	graph.Validate()

	var option struct {
		Series []struct {
			Data json.RawMessage `json:"data"`
		} `json:"series"`
	}
	require.NoError(t, json.Unmarshal([]byte(graph.JSONNotEscaped()), &option))
	require.Len(t, option.Series, 2)
	assert.JSONEq(t, `[{"name":"origin","category":0,"x":0,"y":0},{"name":"vertical","x":0,"y":30},{"name":"horizontal","x":45,"y":0}]`, string(option.Series[0].Data))
	assert.JSONEq(t, `[{"name":"origin","category":0},{"name":"vertical","y":30},{"name":"horizontal","x":45}]`, string(option.Series[1].Data))
	assert.Equal(t, nodes, graph.MultiSeries[0].Data)
}

type graphLabelVisitor struct {
	BaseConfigurationVisitor
	options map[string]interface{}
}

func (v *graphLabelVisitor) Visit(options map[string]interface{}) {
	v.options = options
	nodes := options["series"].(MultiSeries)[0].Data.([]opts.GraphNode)
	nodes[0].Name = "marked"
}

func TestGraphPositionsAfterVisitor(t *testing.T) {
	graph := NewGraph()
	graph.AddSeries("manual", []opts.GraphNode{{Y: 1}}, nil, WithGraphChartOpts(opts.GraphChart{Layout: "none"}))
	visitor := &graphLabelVisitor{}
	graph.Accept(visitor)
	graph.Validate()

	assert.Contains(t, string(graph.JSONNotEscaped()), `"name":"marked"`)
	assert.IsType(t, []opts.GraphNode{}, visitor.options["series"].(MultiSeries)[0].Data)
	assert.IsType(t, []opts.GraphNode{}, graph.JSON()["series"].(MultiSeries)[0].Data)
}

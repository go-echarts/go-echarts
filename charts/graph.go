package charts

import (
	"html/template"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/render"
	"github.com/go-echarts/go-echarts/v2/types"
)

// Graph represents a graph chart.
type Graph struct {
	BaseConfiguration
}

// Type returns the chart type.
func (*Graph) Type() string { return types.ChartGraph }

// NewGraph creates a new graph chart.
func NewGraph() *Graph {
	chart := new(Graph)
	chart.initBaseConfiguration()
	chart.Renderer = render.NewChartRender(chart, chart.Validate)
	return chart
}

// AddSeries adds the new series.
func (c *Graph) AddSeries(name string, nodes []opts.GraphNode, links []opts.GraphLink, options ...SeriesOpts) *Graph {
	series := SingleSeries{Name: name, Type: types.ChartGraph, Links: links, Data: nodes}
	series.ConfigureSeriesOpts(options...)
	c.MultiSeries = append(c.MultiSeries, series)
	return c
}

// SetGlobalOptions sets options for the Graph instance.
func (c *Graph) SetGlobalOptions(options ...GlobalOpts) *Graph {
	c.BaseConfiguration.setBaseGlobalOptions(options...)
	return c
}

// Validate validates the given configuration.
func (c *Graph) Validate() {
	// If there is no layout setting, default layout is set to "force".
	for i := 0; i < len(c.MultiSeries); i++ {
		if c.MultiSeries[i].Layout == "" {
			c.MultiSeries[i].Layout = "force"
		}
	}
	c.Assets.Validate(c.AssetsHost)
}

// JSONNotEscaped prepares the graph for the chart template. Unlike marshaling
// JSON() directly, it can retain zero coordinates based on the series layout.
func (c *Graph) JSONNotEscaped() template.HTML {
	options := c.JSON()
	series, _ := options["series"].(MultiSeries)
	var rendered MultiSeries
	for i := range series {
		if series[i].Type != types.ChartGraph || series[i].Layout != "none" {
			continue
		}
		nodes, _ := series[i].Data.([]opts.GraphNode)
		if data := graphNodePositions(nodes); data != nil {
			if rendered == nil {
				rendered = append(MultiSeries(nil), series...)
			}
			rendered[i].Data = data
		}
	}
	if rendered == nil {
		return marshalChartOptions(options)
	}
	// Visitors may retain the options map and the original series.
	clone := make(map[string]interface{}, len(options))
	for k, v := range options {
		clone[k] = v
	}
	clone["series"] = rendered
	return marshalChartOptions(clone)
}

// Manual layouts need both coordinates, including zero. Automatic layouts
// rely on ECharts to choose any omitted positions.
func graphNodePositions(nodes []opts.GraphNode) interface{} {
	type positionedNode struct {
		*opts.GraphNode
		X float32 `json:"x"`
		Y float32 `json:"y"`
	}

	for i := range nodes {
		if nodes[i].X == 0 || nodes[i].Y == 0 {
			data := make([]positionedNode, len(nodes))
			for j := range nodes {
				data[j] = positionedNode{&nodes[j], nodes[j].X, nodes[j].Y}
			}
			return data
		}
	}
	return nil
}

package charts

import (
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/render"
	"github.com/go-echarts/go-echarts/v2/types"
)

// Liquid represents a liquid chart.
type Liquid struct {
	BaseConfiguration
}

// Type returns the chart type.
func (*Liquid) Type() string { return types.ChartLiquid }

// The liquidFill plugin reads outline.show. Keep the public bool option and
// override its JSON field only when preparing the chart for rendering.
type liquidSeriesOption struct {
	*SingleSeries
	Outline map[string]bool `json:"outline,omitempty"`
}

func liquidSeriesOptions(series MultiSeries) []liquidSeriesOption {
	options := make([]liquidSeriesOption, len(series))
	for i := range series {
		options[i].SingleSeries = &series[i]
		if show := series[i].IsLiquidOutline; show != nil {
			options[i].Outline = map[string]bool{"show": *show}
		}
	}
	return options
}

// NewLiquid creates a new liquid chart.
func NewLiquid() *Liquid {
	c := &Liquid{}
	c.initBaseConfiguration()
	c.Renderer = render.NewChartRender(c, c.Validate)
	c.JSAssets.Add(opts.CompatibleEchartsJS)
	c.JSAssets.Add("echarts-liquidfill.min.js")
	return c
}

// AddSeries adds new data sets.
func (c *Liquid) AddSeries(name string, data []opts.LiquidData, options ...SeriesOpts) *Liquid {
	series := SingleSeries{Name: name, Type: types.ChartLiquid, Data: data}
	series.ConfigureSeriesOpts(options...)
	c.MultiSeries = append(c.MultiSeries, series)
	return c
}

// SetGlobalOptions sets options for the Liquid instance.
func (c *Liquid) SetGlobalOptions(options ...GlobalOpts) *Liquid {
	c.BaseConfiguration.setBaseGlobalOptions(options...)
	return c
}

// Validate validates the given configuration.
func (c *Liquid) Validate() {
	c.Assets.Validate(c.AssetsHost)
}

package charts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/types"
)

func TestGeoScatterCoordinates(t *testing.T) {
	data := []opts.GeoData{{Value: []int{10, 20, 30}}}
	geo := NewGeo()
	geo.AddSeries("places", types.ChartScatter, data,
		WithScatterChartOpts(opts.ScatterChart{Symbol: "pin"}))
	geo.AddSeries("alerts", types.ChartEffectScatter, data,
		WithEffectScatterChartOpts(opts.EffectScatterChart{SymbolSize: 12}))
	geo.Validate()

	series, err := json.Marshal(geo.JSON()["series"])
	assert.NoError(t, err)
	assert.JSONEq(t, `[
		{"name":"places","type":"scatter","coordinateSystem":"geo","symbol":"pin","data":[{"value":[10,20,30]}]},
		{"name":"alerts","type":"effectScatter","coordinateSystem":"geo","symbolSize":12,"data":[{"value":[10,20,30]}]}
	]`, string(series))
}

func TestScatterCoordinateOverrides(t *testing.T) {
	for _, tc := range []struct {
		kind            string
		style, override SeriesOpts
	}{
		{types.ChartScatter, WithScatterChartOpts(opts.ScatterChart{Symbol: "pin"}),
			WithScatterChartOpts(opts.ScatterChart{CoordSystem: "polar"})},
		{types.ChartEffectScatter, WithEffectScatterChartOpts(opts.EffectScatterChart{Symbol: "pin"}),
			WithEffectScatterChartOpts(opts.EffectScatterChart{CoordSystem: "polar"})},
	} {
		t.Run(tc.kind, func(t *testing.T) {
			geo := NewGeo().AddSeries("places", tc.kind, nil)
			geo.SetSeriesOptions(tc.style)
			assert.Equal(t, "geo", geo.MultiSeries[0].CoordSystem)
			geo.SetSeriesOptions(tc.override)
			assert.Equal(t, "polar", geo.MultiSeries[0].CoordSystem)

			var series SingleSeries
			tc.style(&series)
			assert.Empty(t, series.CoordSystem)
		})
	}
}

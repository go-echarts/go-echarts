package charts

import (
	"io"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
)

func TestGaugeAssetsBeforeRender(t *testing.T) {
	gauge := NewGauge()
	assert.Equal(t, []string{"echarts.min.js"}, gauge.JSAssets.Values)
}

func TestGaugeAssetsAfterRender(t *testing.T) {
	gauge := NewGauge()
	err := gauge.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, gauge.JSAssets.Values)
}

func TestGaugeZeroAngle(t *testing.T) {
	data := []opts.GaugeData{{Name: "km/h", Value: 50}}

	gauge := NewGauge()
	gauge.AddSeries("default", data)
	gauge.AddSeries("half", data, WithSeriesOpts(func(s *SingleSeries) {
		s.StartAngle = 180
		s.EndAngle = 0
	}))

	out := gauge.RenderSnippet().Option
	assert.Contains(t, out, `"name":"default","type":"gauge","data":[{"name":"km/h","value":50}]}`)
	assert.Contains(t, out, `"startAngle":180,"endAngle":0`)
}

package charts

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestRadarAssetsBeforeRender(t *testing.T) {
	radar := NewPie()
	assert.Equal(t, []string{"echarts.min.js"}, radar.JSAssets.Values)
}

func TestRadarAssetsAfterRender(t *testing.T) {
	radar := NewRadar()
	err := radar.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, radar.JSAssets.Values)
}

func TestRadarLegendData(t *testing.T) {
	for _, tt := range []struct {
		name string
		data interface{}
		want string
	}{
		{"default", nil, `"legend":{"data":["A","B"]}`},
		{"custom order", []string{"B", "A"}, `"legend":{"data":["B","A"]}`},
		{"hidden", []string{}, `"legend":{"data":[]}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			radar := NewRadar().SetGlobalOptions(WithLegendOpts(opts.Legend{Data: tt.data}))
			radar.AddSeries("A", nil).AddSeries("B", nil)
			assert.Contains(t, string(radar.RenderContent()), tt.want)
		})
	}
}

func TestRadarLegendAfterAddingSeries(t *testing.T) {
	radar := NewRadar().AddSeries("A", nil)
	assert.Contains(t, string(radar.RenderContent()), `"legend":{"data":["A"]}`)
	radar.AddSeries("B", nil)
	assert.Contains(t, string(radar.RenderContent()), `"legend":{"data":["A","B"]}`)
}

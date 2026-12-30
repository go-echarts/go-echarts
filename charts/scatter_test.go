package charts

import (
	"io"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
)

func TestScatterAssetsBeforeRender(t *testing.T) {
	scatter := NewScatter()
	assert.Equal(t, []string{"echarts.min.js"}, scatter.JSAssets.Values)
}

func TestScatterAssetsAfterRender(t *testing.T) {
	scatter := NewScatter()
	err := scatter.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, scatter.JSAssets.Values)
}

func TestScatterSingleAxis(t *testing.T) {
	scatter := NewScatter()
	scatter.Validate()
	assert.NotContains(t, scatter.JSON(), "singleAxis")

	axis := opts.SingleAxis{Type: "value", Min: 0, Max: 100}
	scatter.SetGlobalOptions(WithSingleAxisOpts(axis))
	scatter.AddSeries("scores", []opts.ScatterData{{Value: 42}},
		WithScatterChartOpts(opts.ScatterChart{CoordSystem: "singleAxis"}))
	scatter.Validate()
	assert.Equal(t, axis, scatter.JSON()["singleAxis"])
}

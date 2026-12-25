package charts

import (
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/types"
	"github.com/stretchr/testify/assert"
)

func TestSurface3DSeriesType(t *testing.T) {
	data := []opts.Chart3DData{{Value: []interface{}{0, 0, 1}}}
	surface := NewSurface3D().AddSeries("surface", data)

	assert.Len(t, surface.MultiSeries, 1)
	assert.Equal(t, types.ChartSurface3D, surface.MultiSeries[0].Type)
}

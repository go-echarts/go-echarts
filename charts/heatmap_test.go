package charts

import (
	"io"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
)

func TestHeatMapAssetsBeforeRender(t *testing.T) {
	heatMap := NewHeatMap()
	assert.Equal(t, []string{"echarts.min.js"}, heatMap.JSAssets.Values)
}

func TestHeatMapAssetsAfterRender(t *testing.T) {
	heatMap := NewHeatMap()
	err := heatMap.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, heatMap.JSAssets.Values)
}

func TestHeatMapRenderXAxisData(t *testing.T) {
	t.Run("SetXAxis categories", func(t *testing.T) {
		heatMap := NewHeatMap().SetXAxis([]string{"Mon", "Tue"})
		heatMap.SetGlobalOptions(WithXAxisOpts(opts.XAxis{Type: "category"}))
		assert.Contains(t, string(heatMap.RenderContent()), `"data":["Mon","Tue"]`)
	})

	t.Run("axis option categories", func(t *testing.T) {
		heatMap := NewHeatMap()
		heatMap.SetGlobalOptions(WithXAxisOpts(opts.XAxis{
			Type: "category", Data: []string{"Mon", "Tue"},
		}))
		assert.Contains(t, string(heatMap.RenderContent()), `"data":["Mon","Tue"]`)
	})

	t.Run("calendar hides Cartesian axis", func(t *testing.T) {
		heatMap := NewHeatMap().SetXAxis([]string{"Mon", "Tue"}).AddCalendar(&opts.Calendar{})
		assert.NotContains(t, string(heatMap.RenderContent()), `"xAxis"`)
	})
}

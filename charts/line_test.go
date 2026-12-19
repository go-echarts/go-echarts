package charts

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestLineAssetsBeforeRender(t *testing.T) {
	line := NewLine()
	assert.Equal(t, []string{"echarts.min.js"}, line.JSAssets.Values)
}

func TestLineAssetsAfterRender(t *testing.T) {
	line := NewLine()
	err := line.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, line.JSAssets.Values)
}

func TestLineYAxisOffset(t *testing.T) {
	line := NewLine()
	line.ExtendYAxis(opts.YAxis{Position: "right"}, opts.YAxis{Position: "right", Offset: 64.5})
	line.Validate()

	axes, err := json.Marshal(line.JSON()["yAxis"])
	assert.NoError(t, err)
	assert.JSONEq(t, `[{}, {"position":"right"}, {"position":"right","offset":64.5}]`, string(axes))
}

package charts

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestThemePalette(t *testing.T) {
	dark := WithInitializationOpts(opts.Initialization{Theme: "dark"})
	colors := WithColorsOpts(opts.Colors{"#123456", "#abcdef"})

	line := NewLine()
	assert.NotEmpty(t, line.JSON()["color"])
	line.SetGlobalOptions(dark)
	assert.NotContains(t, line.JSON(), "color")

	for _, options := range [][]GlobalOpts{{dark, colors}, {colors, dark}} {
		chart := NewLine()
		chart.SetGlobalOptions(options...)
		assert.Equal(t, []string{"#123456", "#abcdef"}, chart.JSON()["color"])
		chart.SetGlobalOptions(WithColorsOpts(nil))
		assert.NotContains(t, chart.JSON(), "color")
	}
}

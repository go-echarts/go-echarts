package charts

import (
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
)

func TestRectChartValidateYAxisLabels(t *testing.T) {
	labels := &opts.AxisLabel{Show: opts.Bool(false)}
	rect := NewLine().SetXAxis([]string{"Jan"}).SetGlobalOptions()
	rect.ExtendYAxis(opts.YAxis{AxisLabel: labels})

	rect.Validate()

	assert.Equal(t, []string{"Jan"}, rect.XAxisList[0].Data)
	assert.Nil(t, rect.YAxisList[0].AxisLabel)
	assert.Equal(t, opts.Bool(false), labels.Show)
}

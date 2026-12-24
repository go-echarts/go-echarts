package charts

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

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

func TestLineMarkAreaLabel(t *testing.T) {
	for _, tt := range []struct {
		name  string
		label *opts.Label
		want  string
	}{
		{"hidden", &opts.Label{Show: opts.Bool(false)}, `{"show":false}`},
		{"custom color", &opts.Label{Color: "#a821db"}, `{"color":"#a821db"}`},
		{"omitted", nil, ""},
	} {
		t.Run(tt.name, func(t *testing.T) {
			line := NewLine().AddSeries("Traffic", nil, WithMarkAreaNameCoordItemOpts(opts.MarkAreaNameCoordItem{
				Name:        "Maintenance",
				Coordinate0: []interface{}{"Mon", 1},
				Coordinate1: []interface{}{"Tue", 3},
				Label:       tt.label,
			}))

			data, err := json.Marshal(line.MultiSeries[0].MarkAreas.Data)
			require.NoError(t, err)
			var areas [][]map[string]json.RawMessage
			require.NoError(t, json.Unmarshal(data, &areas))
			require.Len(t, areas, 1)
			require.Len(t, areas[0], 2)
			assert.Equal(t, tt.want, string(areas[0][0]["label"]))
			assert.NotContains(t, areas[0][1], "label")
		})
	}
}

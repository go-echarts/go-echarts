package opts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestPointerShowAboveMarshal(t *testing.T) {
	for _, tt := range []struct {
		name      string
		showAbove *bool
		want      string
	}{
		{"false", Bool(false), `{"showAbove":false}`},
		{"true", Bool(true), `{"showAbove":true}`},
		{"unset", nil, `{}`},
	} {
		t.Run(tt.name, func(t *testing.T) {
			b, err := json.Marshal(Pointer{ShowAbove: tt.showAbove})
			assert.NoError(t, err)
			assert.JSONEq(t, tt.want, string(b))
		})
	}
}

func TestTreeMapChartLeafDepthJSON(t *testing.T) {
	const input = `{"leafDepth":2}`
	var chart TreeMapChart
	if err := json.Unmarshal([]byte(input), &chart); err != nil {
		t.Fatal(err)
	}
	assert.Equal(t, 2, chart.LeafDepth)

	data, err := json.Marshal(TreeMapChart{LeafDepth: 2})
	assert.NoError(t, err)
	assert.JSONEq(t, input, string(data))
}

func TestSankeyLinkZeroValue(t *testing.T) {
	links := []SankeyLink{
		{Source: "A", Target: "B", Value: 0},
		{Source: "A", Target: "C", Value: 9},
	}
	data, err := json.Marshal(links)
	assert.NoError(t, err)
	assert.JSONEq(t, `[
		{"source":"A","target":"B","value":0},
		{"source":"A","target":"C","value":9}
	]`, string(data))
}

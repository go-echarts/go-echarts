package opts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestMarkAreaDataAxes(t *testing.T) {
	data, err := json.Marshal([]MarkAreaData{
		{XAxis: "Mon", YAxis: 0},
		{XAxis: "Tue", YAxis: 40},
	})
	assert.NoError(t, err)
	assert.JSONEq(t, `[{"xAxis":"Mon","yAxis":0},{"xAxis":"Tue","yAxis":40}]`, string(data))
}

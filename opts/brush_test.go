package opts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestBrushLinkKey(t *testing.T) {
	brush := Brush{
		XAxisIndex: "all",
		Brushlink:  "all",
	}

	data, err := json.Marshal(brush)
	if assert.NoError(t, err) {
		assert.JSONEq(t, `{"xAxisIndex":"all","brushLink":"all"}`, string(data))
	}
}

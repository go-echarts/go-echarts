package opts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestAriaLabelData(t *testing.T) {
	aria := Aria{Enabled: Bool(true), Label: &AriaLabel{Enabled: Bool(true)}}
	b, err := json.Marshal(aria)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"enabled":true,"label":{"enabled":true}}`, string(b))

	aria.Label.Data = &AriaData{
		MaxCount:    Int(2),
		PartialData: "First {displayCnt} readings:",
		Separator:   &AriaSeparator{Middle: "; "},
	}
	b, err = json.Marshal(aria)
	assert.NoError(t, err)
	assert.JSONEq(t, `{"enabled":true,"label":{"enabled":true,"data":{
		"maxCount":2,"partialData":"First {displayCnt} readings:","separator":{"middle":"; "}
	}}}`, string(b))
}

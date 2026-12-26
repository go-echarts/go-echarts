package opts

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestToolBoxFeatureWithUserDefinedTools(t *testing.T) {
	feature := ToolBoxFeature{
		UserDefined: map[string]ToolBoxFeatureUserDefined{
			"myExport": {Title: "Export"},
		},
	}

	data, err := json.Marshal(feature)
	if assert.NoError(t, err) {
		assert.JSONEq(t, `{"myExport":{"title":"Export"}}`, string(data))
	}

	feature.Restore = &ToolBoxFeatureRestore{Show: Bool(true)}
	data, err = json.Marshal(feature)
	if assert.NoError(t, err) {
		assert.JSONEq(t, `{"restore":{"show":true},"myExport":{"title":"Export"}}`, string(data))
	}
}

func TestToolBoxFeatureDataZoomDefaults(t *testing.T) {
	zoom := &ToolBoxFeatureDataZoom{Show: Bool(true)}
	feature := ToolBoxFeature{DataZoom: zoom}

	data, err := json.Marshal(feature)
	if assert.NoError(t, err) {
		assert.JSONEq(t, `{"dataZoom":{"show":true}}`, string(data))
	}

	zoom.Icon = map[string]string{"zoom": "path://M0,0L10,10"}
	zoom.Title = map[string]string{"back": "Undo"}
	data, err = json.Marshal(feature)
	if assert.NoError(t, err) {
		assert.JSONEq(t, `{"dataZoom":{"show":true,"icon":{"zoom":"path://M0,0L10,10"},"title":{"back":"Undo"}}}`, string(data))
	}
}

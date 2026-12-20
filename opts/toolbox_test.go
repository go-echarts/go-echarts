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

package charts

import (
	"encoding/json"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestMediaOptions(t *testing.T) {
	bar := NewBar().SetXAxis([]string{"A"}).AddSeries("count", []opts.BarData{{Value: 3}})
	bar.SetGlobalOptions(WithMediaOpts())
	bar.Validate()
	assert.NotContains(t, bar.JSON(), "media")
	series, err := json.Marshal(bar.JSON()["series"])
	require.NoError(t, err)

	bar.SetGlobalOptions(WithMediaOpts(opts.Media{
		Query:  &opts.MediaQuery{MinWidth: opts.Int(0), MaxWidth: opts.Int(480)},
		Option: map[string]interface{}{"legend": opts.Legend{Show: opts.Bool(false)}},
	}))
	bar.SetGlobalOptions(WithMediaOpts(
		opts.Media{
			Query: &opts.MediaQuery{
				MinHeight: opts.Int(300), MaxHeight: opts.Int(640),
				MinAspectRatio: opts.Float(0.5), MaxAspectRatio: opts.Float(1.25),
			},
			Option: map[string]interface{}{"series": []map[string]interface{}{{"barWidth": 8}}},
		},
		opts.Media{Option: map[string]interface{}{"legend": opts.Legend{Show: opts.Bool(true)}}},
	))
	const rules = `[
		{"query":{"minWidth":0,"maxWidth":480},"option":{"legend":{"show":false}}},
		{"query":{"minHeight":300,"maxHeight":640,"minAspectRatio":0.5,"maxAspectRatio":1.25},
		 "option":{"series":[{"barWidth":8}]}},
		{"option":{"legend":{"show":true}}}
	]`

	raw, err := json.Marshal(bar.JSON())
	require.NoError(t, err)
	for _, data := range []string{string(raw), string(bar.JSONNotEscaped()), bar.RenderSnippet().Option} {
		var fields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal([]byte(data), &fields))
		assert.JSONEq(t, rules, string(fields["media"]))
		assert.Contains(t, fields, "xAxis")
		assert.JSONEq(t, string(series), string(fields["series"]))
	}
}

func TestMediaDefaultAndEmptyQuery(t *testing.T) {
	pie := NewPie()
	pie.SetGlobalOptions(WithMediaOpts(
		opts.Media{Query: &opts.MediaQuery{}, Option: map[string]interface{}{"color": []string{"green"}}},
		opts.Media{Option: map[string]interface{}{"color": []string{"blue"}}},
	))
	raw, err := json.Marshal(pie.JSON()["media"])
	require.NoError(t, err)
	assert.JSONEq(t, `[{"query":{},"option":{"color":["green"]}},{"option":{"color":["blue"]}}]`, string(raw))
}

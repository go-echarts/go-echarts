package charts

import (
	"encoding/json"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestLiquidOutline(t *testing.T) {
	chart := NewLiquid()
	for _, show := range []*bool{nil, opts.Bool(true), opts.Bool(false)} {
		chart.AddSeries("fill", []opts.LiquidData{{Value: 0.6}}, WithLiquidChartOpts(opts.LiquidChart{
			IsShowOutline:   show,
			IsWaveAnimation: opts.Bool(false),
		}))
	}
	chart.Validate()

	data, err := json.Marshal(chart.JSON()["series"])
	if err != nil {
		t.Fatal(err)
	}
	var series []map[string]json.RawMessage
	if err := json.Unmarshal(data, &series); err != nil {
		t.Fatal(err)
	}
	for i, want := range []string{"", `{"show":true}`, `{"show":false}`} {
		if got := string(series[i]["outline"]); got != want {
			t.Errorf("series %d: outline = %q, want %q", i, got, want)
		}
		if got := string(series[i]["waveAnimation"]); got != "false" {
			t.Errorf("series %d: waveAnimation = %q, want false", i, got)
		}
	}
}

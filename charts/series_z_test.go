package charts

import (
	"encoding/json"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestSeriesZOrder(t *testing.T) {
	for _, tc := range []struct {
		z    *int
		want string
	}{
		{nil, ""},
		{opts.Int(0), "0"},
		{opts.Int(5), "5"},
	} {
		var series SingleSeries
		WithSeriesOpts(func(s *SingleSeries) { s.Z = tc.z })(&series)

		data, err := json.Marshal(series)
		if err != nil {
			t.Fatal(err)
		}
		var fields map[string]json.RawMessage
		if err := json.Unmarshal(data, &fields); err != nil {
			t.Fatal(err)
		}
		if got := string(fields["z"]); got != tc.want {
			t.Errorf("serialized z = %q, want %q", got, tc.want)
		}
	}
}

package charts

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestWordCloudAssetsBeforeRender(t *testing.T) {
	wc := NewWordCloud()
	assert.Equal(t, []string{"echarts.min.js", "echarts@4.min.js", "echarts-wordcloud.min.js"}, wc.JSAssets.Values)
}

func TestWordCloudAssetsAfterRender(t *testing.T) {
	wc := NewWordCloud()
	err := wc.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js", host + "echarts@4.min.js", host + "echarts-wordcloud.min.js"}, wc.JSAssets.Values)
}

func TestWordCloudTextStyle(t *testing.T) {
	for _, tt := range []struct {
		name  string
		style *opts.TextStyle
		want  opts.TextStyle
	}{
		{"flat", &opts.TextStyle{Color: "navy", FontFamily: "Georgia"}, opts.TextStyle{Color: "navy", FontFamily: "Georgia"}},
		{"nested", &opts.TextStyle{Normal: &opts.TextStyle{Color: "teal"}}, opts.TextStyle{Color: "teal"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			wc := NewWordCloud().AddSeries("Words", nil, WithSeriesOpts(func(s *SingleSeries) {
				s.TextStyle = tt.style
			}))
			assert.Equal(t, &opts.TextStyle{Normal: &tt.want}, wc.MultiSeries[0].TextStyle)
		})
	}
}

func TestWordCloudDefaultTextColor(t *testing.T) {
	style := &opts.TextStyle{FontWeight: "bold"}
	wc := NewWordCloud().AddSeries("Words", nil, WithSeriesOpts(func(s *SingleSeries) {
		s.TextStyle = style
	}))
	normal := wc.MultiSeries[0].TextStyle.Normal
	assert.Equal(t, "bold", normal.FontWeight)
	assert.Equal(t, string(opts.FuncOpts(wcTextColor)), normal.Color)
	assert.Empty(t, style.Color)
}

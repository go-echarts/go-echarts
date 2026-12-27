package charts

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/event"
	"github.com/go-echarts/go-echarts/v2/opts"
)

const host = "https://go-echarts.github.io/go-echarts-assets/assets/"

func TestBarAssetsBeforeRender(t *testing.T) {
	bar := NewBar()
	assert.Equal(t, bar.JSAssets.Values, []string{"echarts.min.js"})
}

func TestBarAssetsAfterRender(t *testing.T) {
	bar := NewBar()
	err := bar.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, bar.JSAssets.Values)
}

func TestBarDefaultValue(t *testing.T) {
	bar := NewBar()
	err := bar.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, "900px", bar.Initialization.Width)
	assert.Equal(t, "500px", bar.Initialization.Height)
	assert.Equal(t, "Awesome go-echarts", bar.PageTitle)
	assert.Equal(t, host, bar.AssetsHost)
}

func TestBarChartIDInScript(t *testing.T) {
	for _, tt := range []struct{ id, instance, option string }{
		{"q-1", "$goecharts_712d31", "$option_712d31"},
		{"q_1", "goecharts_q_1", "option_q_1"},
		{"712d31", "goecharts_712d31", "option_712d31"},
		{"市值", "goecharts_市值", "option_市值"},
	} {
		t.Run(tt.id, func(t *testing.T) {
			bar := NewBar()
			handler := opts.FuncOpts("function(){%MY_ECHARTS%.resize();}")
			bar.SetGlobalOptions(
				WithInitializationOpts(opts.Initialization{ChartID: tt.id}),
				WithEventListeners(
					event.Listener{EventName: "click", Handler: handler},
					event.Listener{EventName: "mouseover", Query: "'series'", Handler: handler},
				),
			)
			bar.AddJSFuncStrs("%MY_ECHARTS%.clear();")

			snippet := bar.RenderSnippet()
			assert.Contains(t, snippet.Element, `id="`+tt.id+`"`)
			assert.Contains(t, snippet.Script, "let "+tt.instance+" = echarts.init(document.getElementById('"+tt.id+"')")
			assert.Contains(t, snippet.Script, "let "+tt.option+" = ")
			assert.Contains(t, snippet.Script, tt.instance+".setOption("+tt.option+")")
			assert.Contains(t, snippet.Script, tt.instance+`.on("click", function(){`+tt.instance+".resize();})")
			assert.Contains(t, snippet.Script, tt.instance+`.on("mouseover", 'series', function(){`+tt.instance+".resize();})")
			assert.Contains(t, snippet.Script, tt.instance+".clear();")
		})
	}
}

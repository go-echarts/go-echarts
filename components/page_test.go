package components_test

import (
	"strings"
	"testing"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
)

func TestReuseChartAcrossPages(t *testing.T) {
	bar := charts.NewBar()
	bar.SetGlobalOptions(charts.WithInitializationOpts(opts.Initialization{AssetsHost: "/charts/"}))
	bar.JSAssets.Add("plugin.js")
	bar.CSSAssets.Add("style.css")
	bar.AddCustomizedJSAssets("/custom/tracker.js")

	for _, host := range []string{"/first/", "/second/"} {
		page := components.NewPage().SetAssetsHost(host).AddCharts(bar)
		html := string(page.RenderContent())
		assert.Equal(t, 1, strings.Count(html, "echarts.min.js"))
		assert.Contains(t, html, `src="`+host+`echarts.min.js"`)
		assert.Contains(t, html, `src="`+host+`plugin.js"`)
		assert.Contains(t, html, `href="`+host+`style.css"`)
		assert.Contains(t, html, `src="/custom/tracker.js"`)
	}
}

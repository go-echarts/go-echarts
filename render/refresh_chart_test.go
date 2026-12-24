package render_test

import (
	"github.com/go-echarts/go-echarts/v2/charts"
	"strings"
	"testing"
)

func TestRenderRefreshesXAxis(t *testing.T) {
	c := charts.NewLine()
	c.SetXAxis([]string{"first-label"})
	c.RenderContent()
	c.SetXAxis([]string{"second-label"})
	if !strings.Contains(c.RenderSnippet().Option, "second-label") {
		t.Fatal("snippet used stale axis data")
	}
	c.SetXAxis([]string{"third-label"})
	if !strings.Contains(string(c.RenderContent()), "third-label") {
		t.Fatal("content used stale axis data")
	}
}

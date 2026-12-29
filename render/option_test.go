package render_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"math"
	"testing"

	"github.com/go-echarts/go-echarts/v2/charts"
	"github.com/go-echarts/go-echarts/v2/components"
	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/go-echarts/go-echarts/v2/render"
)

func TestRenderOptionEncodingError(t *testing.T) {
	bad := charts.NewBoxPlot().AddSeries("samples", []opts.BoxPlotData{
		{Value: []float64{1, math.NaN(), 3, 4, 5}},
	})
	page := components.NewPage().AddCharts(charts.NewBar(), bad)
	for name, renderer := range map[string]render.Renderer{"chart": bad, "page": page} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			err := renderer.Render(&out)
			var unsupported *json.UnsupportedValueError
			if !errors.As(err, &unsupported) {
				t.Errorf("expected JSON encoding error, got %v", err)
			}
			if out.Len() != 0 {
				t.Errorf("wrote %d bytes of incomplete output", out.Len())
			}
		})
	}
}

func TestRenderValidOptions(t *testing.T) {
	chart := charts.NewBar().AddSeries("a < b", []opts.BarData{{Value: 1}})
	page := components.NewPage().AddCharts(chart)
	for name, renderer := range map[string]render.Renderer{"chart": chart, "page": page} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			if err := renderer.Render(&out); err != nil {
				t.Fatal(err)
			}
			if !bytes.Contains(out.Bytes(), []byte("a < b")) || !bytes.Equal(out.Bytes(), renderer.RenderContent()) {
				t.Error("expected the same unescaped options as RenderContent")
			}
		})
	}
}

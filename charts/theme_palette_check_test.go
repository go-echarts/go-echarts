package charts

import (
	"github.com/go-echarts/go-echarts/v2/opts"
	"testing"
)

func TestDarkThemeExplicitPalette(t *testing.T) {
	c := NewLine()
	c.SetGlobalOptions(WithInitializationOpts(opts.Initialization{Theme: "dark"}))
	if _, ok := c.JSON()["color"]; ok {
		t.Fatal("unexpected palette override")
	}
	c.SetGlobalOptions(WithColorsOpts(opts.Colors{"red"}))
	if got, ok := c.JSON()["color"].([]string); !ok || len(got) != 1 || got[0] != "red" {
		t.Fatalf("unexpected palette: %v", got)
	}
}

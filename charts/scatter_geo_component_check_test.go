package charts

import (
	"github.com/go-echarts/go-echarts/v2/opts"
	"testing"
)

func TestScatterExplicitGeoComponent(t *testing.T) {
	c := NewScatter()
	if _, ok := c.JSON()["geo"]; ok {
		t.Fatal("unexpected default geo component")
	}
	c.SetGlobalOptions(WithGeoComponentOpts(opts.GeoComponent{Map: "custom"}))
	if _, ok := c.JSON()["geo"]; !ok {
		t.Fatal("missing configured geo component")
	}
}

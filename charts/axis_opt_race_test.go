package charts

import (
	"github.com/go-echarts/go-echarts/v2/opts"
	"testing"
)

func TestConcurrentAxisOptions(t *testing.T) {
	x := WithXAxisOpts(opts.XAxis{})
	y := WithYAxisOpts(opts.YAxis{})
	first, second := NewLine(), NewLine()
	done := make(chan struct{})
	go func() {
		first.SetGlobalOptions(x, y)
		close(done)
	}()
	second.SetGlobalOptions(x, y)
	<-done
}

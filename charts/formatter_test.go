package charts

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestTooltipFormatterLineEndings(t *testing.T) {
	for _, newline := range []string{"\n", "\r\n"} {
		bar := NewBar()
		fn := "function (p) {" + newline + "\treturn p.name;" + newline + "}"
		bar.SetGlobalOptions(WithTooltipOpts(opts.Tooltip{Formatter: opts.FuncOpts(fn)}))

		assert.Contains(t, string(bar.RenderContent()), `"formatter":function (p) {return p.name;}`, "newline %q", newline)
	}
}

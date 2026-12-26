package charts

import (
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
)

func TestGlobalAnimationOptions(t *testing.T) {
	bar := NewBar()
	defaults := string(bar.RenderContent())
	bar.AnimationThreshold = opts.Int(0)
	bar.AnimationDuration = opts.FuncOpts("function () { return 400; }")
	bar.AnimationEasing = "linear"
	bar.AnimationDelay = opts.FuncOpts("function (i) { return i * 100; }")
	bar.AnimationDurationUpdate = opts.FuncOpts("function () { return 300; }")
	bar.AnimationEasingUpdate = "quadraticOut"
	bar.AnimationDelayUpdate = opts.FuncOpts("function (i) { return i * 50; }")

	rendered := string(bar.RenderContent())
	for key, want := range map[string]string{
		"animationThreshold":      "0",
		"animationDuration":       "function () { return 400; }",
		"animationEasing":         `"linear"`,
		"animationDelay":          "function (i) { return i * 100; }",
		"animationDurationUpdate": "function () { return 300; }",
		"animationEasingUpdate":   `"quadraticOut"`,
		"animationDelayUpdate":    "function (i) { return i * 50; }",
	} {
		assert.NotContains(t, defaults, `"`+key+`":`)
		assert.Contains(t, rendered, `"`+key+`":`+want)
	}
}

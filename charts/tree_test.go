package charts

import (
	"encoding/json"
	"io"
	"testing"

	"github.com/go-echarts/go-echarts/v2/opts"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTreeAssetsBeforeRender(t *testing.T) {
	tree := NewTree()
	assert.Equal(t, []string{"echarts.min.js"}, tree.JSAssets.Values)
}

func TestTreeAssetsAfterRender(t *testing.T) {
	tree := NewTree()
	err := tree.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, tree.JSAssets.Values)
}

func TestWithTreeOptsPreservesLabel(t *testing.T) {
	tree := NewTree()
	tree.AddSeries("Storage", []opts.TreeData{{Name: "Docs", Value: 12}},
		WithLabelOpts(opts.Label{Formatter: "{b} ({c} MB)", Color: "#1a6e45"}),
		WithTreeOpts(opts.TreeChart{Orient: "TB"}),
	)

	var option struct {
		Series []map[string]interface{} `json:"series"`
	}
	require.NoError(t, json.Unmarshal([]byte(tree.RenderSnippet().Option), &option))
	require.Len(t, option.Series, 1)
	assert.Equal(t, "TB", option.Series[0]["orient"])
	assert.Equal(t, map[string]interface{}{
		"formatter": "{b} ({c} MB)",
		"color":     "#1a6e45",
	}, option.Series[0]["label"])
}

func TestWithTreeOptsOverridesLabel(t *testing.T) {
	tree := NewTree()
	label := &opts.Label{Show: opts.Bool(false)}
	tree.AddSeries("Storage", nil,
		WithLabelOpts(opts.Label{Show: opts.Bool(true)}),
		WithTreeOpts(opts.TreeChart{Label: label}),
	)
	assert.Equal(t, label, tree.MultiSeries[0].Label)
}

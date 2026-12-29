package charts

import (
	"io"
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/go-echarts/go-echarts/v2/opts"
)

func TestParallelAssetsBeforeRender(t *testing.T) {
	parallel := NewParallel()
	assert.Equal(t, []string{"echarts.min.js"}, parallel.JSAssets.Values)
}

func TestParallelAssetsAfterRender(t *testing.T) {
	parallel := NewParallel()
	err := parallel.Render(io.Discard)
	assert.NoError(t, err)
	assert.Equal(t, []string{host + "echarts.min.js"}, parallel.JSAssets.Values)
}

func TestParallelAxisDimensions(t *testing.T) {
	parallel := NewParallel().SetGlobalOptions(WithParallelAxisList([]opts.ParallelAxis{
		{Dim: 1, Name: "B"},
		{Dim: 0, Name: "A"},
	}))
	assert.Contains(t, parallel.RenderSnippet().Option, `"parallelAxis":[{"dim":1,"name":"B"},{"dim":0,"name":"A"}]`)
}

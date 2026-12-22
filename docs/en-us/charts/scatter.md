<!-- tabs:start -->

#### **:art: Charts**
<iframe src="https://go-echarts.github.io/examples/scatter.html" height="800"> </iframe>

#### **:musical_keyboard: Code**

```go
[ExamplesCODE = scatter.go ]

```

<!-- tabs:end -->

### Customize symbols when using a dataset

When a scatter series reads its data from a dataset, use
`charts.WithScatterChartOpts` to set its symbol and size. This sets the symbol
for the whole series without modifying the rows in `dataset.source`.

```go
scatter := charts.NewScatter()
scatter.SetGlobalOptions(
    charts.WithTitleOpts(opts.Title{Title: "Dataset scatter symbols"}),
    charts.WithXAxisOpts(opts.XAxis{Type: "value", Name: "Hours"}),
    charts.WithYAxisOpts(opts.YAxis{Type: "value", Name: "Score"}),
)

scatter.AddDataset(opts.Dataset{
    Source: [][]interface{}{
        {"hours", "score"},
        {1, 45},
        {2, 63},
        {4, 82},
    },
})
scatter.AddSeries("Scores", nil,
    charts.WithEncodeOpts(opts.Encode{X: "hours", Y: "score"}),
    charts.WithScatterChartOpts(opts.ScatterChart{
        Symbol:     "diamond",
        SymbolSize: 24,
    }),
)
```

The `nil` series data lets ECharts use the dataset. The encode option maps
the named dataset columns to the axes, and all three points use the same
diamond symbol.

---

<!-- tabs:start -->

#### **:art: Charts**
<iframe src="https://go-echarts.github.io/examples/effectscatter.html" height="800"> </iframe>

#### **:musical_keyboard: Code**

```go
[ExamplesCODE = effectscatter.go ]

```

<!-- tabs:end -->

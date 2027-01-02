package render

import (
	"html"
	"io"

	"github.com/go-echarts/go-echarts/v2/templates"
)

type chartRender struct {
	BaseRender
	c interface{}
	// before the pre-process functions for chart, it only calls once to support multi renders
	before []func()
}

// NewChartRender returns a render implementation for Chart.
func NewChartRender(c interface{}, before ...func()) Renderer {
	return &chartRender{c: c, before: before}
}

// Render renders the chart(s) into the given io.Writer.
func (r *chartRender) Render(w io.Writer) error {
	content, err := r.renderContent()
	if err != nil {
		return err
	}
	_, err = w.Write(content)
	return err
}

func (r *chartRender) RenderContent() []byte {
	return mustContent(r.renderContent())
}

func (r *chartRender) renderContent() ([]byte, error) {
	for _, fn := range r.before {
		fn()
	}

	r.before = []func(){}

	contents := []string{templates.HeaderTpl, templates.BaseTpl, templates.ChartTpl}
	return renderTemplate(ModChart, contents, r.c)
}

func (r *chartRender) RenderSnippet() ChartSnippet {
	for _, fn := range r.before {
		fn()
	}

	r.before = []func(){}

	renderPart := func(part string) string {
		return string(mustContent(renderTemplate(ModChart, []string{templates.BaseTpl, part}, r.c)))
	}
	return ChartSnippet{
		Element: renderPart(templates.BaseElementTpl),
		Script:  renderPart(templates.BaseScriptTpl),
		Option:  html.UnescapeString(renderPart(templates.BaseOptionTpl)),
	}
}

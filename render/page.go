package render

import (
	"io"

	"github.com/go-echarts/go-echarts/v2/templates"
)

type pageRender struct {
	BaseRender
	c      interface{}
	before []func()
}

// NewPageRender returns a render implementation for Page.
func NewPageRender(c interface{}, before ...func()) Renderer {
	return &pageRender{c: c, before: before}
}

// Render renders the chart(s) into the given io.Writer.
func (r *pageRender) Render(w io.Writer) error {
	content, err := r.renderContent()
	if err != nil {
		return err
	}
	_, err = w.Write(content)
	return err
}

func (r *pageRender) RenderContent() []byte {
	return mustContent(r.renderContent())
}

func (r *pageRender) renderContent() ([]byte, error) {
	for _, fn := range r.before {
		fn()
	}

	contents := []string{templates.HeaderTpl, templates.BaseTpl, templates.PageTpl}
	return renderTemplate(ModPage, contents, r.c)
}

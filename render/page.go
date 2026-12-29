package render

import (
	"bytes"
	"html/template"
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
	return renderTo(w, r.template(), ModPage, r.c)
}

func (r *pageRender) template() *template.Template {
	for _, fn := range r.before {
		fn()
	}

	contents := []string{templates.HeaderTpl, templates.BaseTpl, templates.PageTpl}
	return MustTemplate(ModPage, contents)
}

func (r *pageRender) RenderContent() []byte {
	tpl := r.template()
	var buf bytes.Buffer
	if err := tpl.ExecuteTemplate(&buf, ModPage, r.c); err != nil {
		panic(err)
	}

	return pat.ReplaceAll(buf.Bytes(), []byte(""))
}

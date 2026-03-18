package utils

import (
	"fmt"
	"html/template"
	"net/http"
	"path/filepath"
	"sync"
)

// TemplateRenderer manages page templates, each paired with the base layout.
type TemplateRenderer struct {
	templates map[string]*template.Template
	mu        sync.RWMutex
}

// NewTemplateRenderer parses each page template together with base.html
// so that ExecuteTemplate(w, "pagename.html", data) renders the full page.
func NewTemplateRenderer(templateDir string) (*TemplateRenderer, error) {
	tr := &TemplateRenderer{
		templates: make(map[string]*template.Template),
	}

	basePath := filepath.Join(templateDir, "base.html")

	pages, err := filepath.Glob(filepath.Join(templateDir, "*.html"))
	if err != nil {
		return nil, fmt.Errorf("failed to glob templates: %w", err)
	}

	for _, page := range pages {
		name := filepath.Base(page)
		if name == "base.html" {
			continue
		}

		t, err := template.New("").Funcs(TemplateFuncs()).ParseFiles(basePath, page)
		if err != nil {
			return nil, fmt.Errorf("failed to parse template %s: %w", name, err)
		}

		tr.templates[name] = t
	}

	return tr, nil
}

// Render executes a named page template. It renders the "base" block,
// which in turn calls {{template "content" .}} from the page file.
func (tr *TemplateRenderer) Render(w http.ResponseWriter, name string, data interface{}) error {
	tr.mu.RLock()
	t, ok := tr.templates[name]
	tr.mu.RUnlock()

	if !ok {
		return fmt.Errorf("template %q not found", name)
	}

	return t.ExecuteTemplate(w, "base", data)
}

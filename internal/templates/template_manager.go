package templates

import (
	"embed"
	"html/template"
	"net/http"
	"strings"
	"encoding/json"
)

//go:embed *.html
var templatesFS embed.FS

// Manager handles template rendering.
type Manager struct {
	templates *template.Template
}

// New creates a new template manager.
func New() *Manager {
	tpl := template.Must(template.New("").
		Funcs(template.FuncMap{
			"eq": func(a, b string) bool { return a == b },
			"split": func(s string) []string {
				if s == "" {
					return nil
				}
				return strings.Split(s, ",")
			},
			"add1": func(i int) int { return i + 1 },
			"mul": func(a, b int) int { return a * b },
			"dict": func(values ...interface{}) map[string]interface{} {
				if len(values)%2 != 0 {
					return nil
				}
				dict := make(map[string]interface{})
				for i := 0; i < len(values); i += 2 {
					key, ok := values[i].(string)
					if !ok {
						return nil
					}
					dict[key] = values[i+1]
				}
				return dict
			},
			"slice": func(s string, start, end int) string {
				if start >= len(s) {
					return ""
				}
				if end > len(s) {
					end = len(s)
				}
				return s[start:end]
			},
			"upper": strings.ToUpper,
			"js": func(v interface{}) template.JS {
				b, _ := json.Marshal(v)
				return template.JS(b)
			},
		}).
		ParseFS(templatesFS, "*.html"))

	return &Manager{templates: tpl}
}

// ExecuteTemplate executes a template and writes it to the response writer.
func (m *Manager) ExecuteTemplate(w http.ResponseWriter, name string, data interface{}) error {
	return m.templates.ExecuteTemplate(w, name, data)
}

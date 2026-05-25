package tmpl

import (
	"bytes"
	"fmt"
	"io/fs"
	"strings"
	"text/template"
	"time"
)

type Engine struct {
	templates map[string]*template.Template
	funcs     template.FuncMap
}

func NewEngine(fsys fs.FS) (*Engine, error) {
	funcs := template.FuncMap{
		"upper":   strings.ToUpper,
		"lower":   strings.ToLower,
		"title":   strings.Title, //nolint:staticcheck
		"now":     func() string { return time.Now().Format("02 January 2006") },
		"default": func(def, val interface{}) interface{} {
			if val == nil || val == "" {
				return def
			}
			return val
		},
		"spell_days": spellDays,
	}

	entries, err := fs.ReadDir(fsys, ".")
	if err != nil {
		return nil, fmt.Errorf("tmpl: read dir: %w", err)
	}

	e := &Engine{templates: make(map[string]*template.Template), funcs: funcs}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".tmpl") {
			continue
		}
		name := strings.TrimSuffix(entry.Name(), ".tmpl")
		data, err := fs.ReadFile(fsys, entry.Name())
		if err != nil {
			return nil, fmt.Errorf("tmpl: read %s: %w", entry.Name(), err)
		}
		t, err := template.New(name).Funcs(funcs).Parse(string(data))
		if err != nil {
			return nil, fmt.Errorf("tmpl: parse %s: %w", name, err)
		}
		e.templates[name] = t
	}
	return e, nil
}

func (e *Engine) Render(name string, vars map[string]interface{}) (string, error) {
	t, ok := e.templates[name]
	if !ok {
		return "", fmt.Errorf("tmpl: unknown template %q", name)
	}
	var buf bytes.Buffer
	if err := t.Execute(&buf, vars); err != nil {
		return "", fmt.Errorf("tmpl: execute %q: %w", name, err)
	}
	return buf.String(), nil
}

func (e *Engine) Names() []string {
	names := make([]string, 0, len(e.templates))
	for k := range e.templates {
		names = append(names, k)
	}
	return names
}

func spellDays(v interface{}) string {
	words := map[interface{}]string{
		"7": "seven", "10": "ten", "14": "fourteen", "15": "fifteen",
		"30": "thirty", 7: "seven", 10: "ten", 14: "fourteen", 15: "fifteen", 30: "thirty",
	}
	if w, ok := words[v]; ok {
		return w
	}
	return fmt.Sprintf("%v", v)
}

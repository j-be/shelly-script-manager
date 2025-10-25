package renderer

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"text/template"
)

func RenderTemplate(tmplPath string, data map[string]interface{}) (*bytes.Buffer, error) {
	absPath, err := filepath.Abs(tmplPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve template path: %v", err)
	}

	tmplBytes, err := os.ReadFile(absPath)
	if err != nil {
		return nil, fmt.Errorf("failed to read template %q: %v", absPath, err)
	}

	tmpl, err := template.New(filepath.Base(absPath)).Parse(string(tmplBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to parse template: %v", err)
	}

	var rendered bytes.Buffer
	if err := tmpl.Execute(&rendered, map[string]interface{}{"Values": data}); err != nil {
		return nil, fmt.Errorf("failed to execute template: %v", err)
	}

	return &rendered, nil
}

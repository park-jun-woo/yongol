//ff:func feature=external type=generator control=sequence
//ff:what render — templates/<name>을 data로 채우고 gofmt한 Go 원문
package external

import (
	"bytes"
	"fmt"
	"go/format"
	"text/template"
)

// render executes templates/<name> with data and gofmt-s the result, so a
// template that renders invalid Go is an error.
func render(name string, data any) ([]byte, error) {
	tmpl, err := template.ParseFS(templateFS, "templates/"+name)
	if err != nil {
		return nil, err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return nil, err
	}
	out, err := format.Source(buf.Bytes())
	if err != nil {
		return nil, fmt.Errorf("%s: %w", name, err)
	}
	return out, nil
}

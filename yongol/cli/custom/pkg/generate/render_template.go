//ff:func feature=generate type=generator control=sequence
//ff:what renderTemplate — templates/<name>(공용 조각 server_parts.go.tmpl과 service_parts.go.tmpl을 함께 읽는다)을 data로 채워 path에 쓴다(.go면 gofmt)
package generate

import (
	"bytes"
	"fmt"
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"text/template"
)

// renderTemplate executes templates/<name> with data and writes the result
// to path, creating its directory and overwriting it. A .go result is
// gofmt-ed first, so a template that renders invalid Go is an error. The
// named parts of server_parts.go.tmpl and service_parts.go.tmpl are defined
// for every template.
func renderTemplate(name, path string, data any) error {
	tmpl, err := template.ParseFS(templateFS, "templates/"+name, "templates/server_parts.go.tmpl", "templates/service_parts.go.tmpl")
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, data); err != nil {
		return err
	}
	out := buf.Bytes()
	if strings.HasSuffix(path, ".go") {
		if out, err = format.Source(out); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, out, 0o644)
}

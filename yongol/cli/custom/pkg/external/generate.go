//ff:func feature=external type=generator control=sequence
//ff:what Generate — OpenAPI 원본(파일·URL)에서 TANGDOWN do 패키지를 out에 만든다: operation마다 do, Funcs, 공용 클라이언트
package external

import (
	"errors"
	"fmt"
	"strings"
)

// Generate reads the OpenAPI 3 document source (a file, or an http(s) URL)
// and writes into the folder out a Go package named after it: one TANGDOWN
// do per operation (func X(ctx tangine.Context, backing tangine.Backing)
// error), var Funcs listing them with their Usage, and client.go, the
// shared HTTP client. Every file starts with the line marker. Operations
// that cannot become a do are skipped, the Report saying why; earlier
// generated files no longer written are reported as Stale, never removed.
// Nothing is written when the document cannot be read, parsed or
// validated, out gives no package name, or no operation is left.
func Generate(source, out string) (Report, error) {
	data, err := readSource(source)
	if err != nil {
		return Report{}, err
	}
	doc, err := loadDoc(data)
	if err != nil {
		return Report{}, err
	}
	pkg, err := packageName(out)
	if err != nil {
		return Report{}, err
	}
	ops, skipped := operations(doc)
	rep := Report{Package: pkg, Skipped: skipped}
	if len(ops) == 0 {
		return rep, errors.New("no operation to generate")
	}
	title := pkg
	if doc.Info != nil && oneLine(doc.Info.Title) != "" {
		title = oneLine(doc.Info.Title)
	}
	if strings.HasPrefix(source, "https://") || strings.HasPrefix(source, "http://") {
		source, _, _ = strings.Cut(source, "?")
		source, _, _ = strings.Cut(source, "#")
	}
	files, err := renderFiles(pkg, title, oneLine(source), serverURL(doc, source), ops)
	if err != nil {
		return rep, fmt.Errorf("render: %w", err)
	}
	if err := writeFiles(out, files); err != nil {
		return rep, err
	}
	for _, o := range ops {
		rep.Funcs = append(rep.Funcs, o.Name)
	}
	rep.Stale = staleFiles(out, files)
	return rep, nil
}

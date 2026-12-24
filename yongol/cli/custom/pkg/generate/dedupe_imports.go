//ff:func feature=generate type=generator control=iteration dimension=2
//ff:what dedupeImports — Go 파일 하나에서 같은 이름·경로로 겹친 import를 하나만 남긴다(sqlc가 overrides로 pgtype을 두 번 넣는 경우)
package generate

import (
	"bytes"
	"go/ast"
	"go/format"
	"go/parser"
	"go/token"
	"os"
	"path"
	"strconv"
)

// dedupeImports rewrites the Go file at p without repeated imports: an
// import with the same path and the same effective name as an earlier one
// (sqlc writes `"…/pgtype"` and `pgtype "…/pgtype"` when sqlc.yaml
// overrides a type with the package it uses anyway) is dropped. A file
// without repeats is left untouched.
func dedupeImports(p string) error {
	fset := token.NewFileSet()
	f, err := parser.ParseFile(fset, p, nil, parser.ParseComments)
	if err != nil {
		return err
	}
	seen, dropped := map[string]bool{}, false
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.IMPORT {
			continue
		}
		kept := g.Specs[:0]
		for _, s := range g.Specs {
			im := s.(*ast.ImportSpec)
			ip, _ := strconv.Unquote(im.Path.Value)
			name := path.Base(ip)
			if im.Name != nil {
				name = im.Name.Name
			}
			if seen[name+" "+ip] {
				dropped = true
				continue
			}
			seen[name+" "+ip] = true
			kept = append(kept, s)
		}
		g.Specs = kept
	}
	if !dropped {
		return nil
	}
	var buf bytes.Buffer
	format.Node(&buf, fset, f)
	return os.WriteFile(p, buf.Bytes(), 0o644)
}

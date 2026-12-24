//ff:func feature=generate type=util control=iteration dimension=2
//ff:what typeSpecs — Go 파일의 모든 type 선언(소스 순서)
package generate

import (
	"go/ast"
	"go/token"
)

// typeSpecs returns every type declaration of f in source order.
func typeSpecs(f *ast.File) []*ast.TypeSpec {
	var out []*ast.TypeSpec
	for _, d := range f.Decls {
		g, ok := d.(*ast.GenDecl)
		if !ok || g.Tok != token.TYPE {
			continue
		}
		for _, s := range g.Specs {
			out = append(out, s.(*ast.TypeSpec))
		}
	}
	return out
}

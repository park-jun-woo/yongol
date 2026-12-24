//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-020 — 참조 경로가 Go 패키지 논리 경로·yongol 내장·사용자 코드 internal/<경로>·자원 문서 패키지 ..(흐름 문서만) 중 어느 것도 아니다
package tangdown

import (
	"fmt"
	"path/filepath"
)

// tg22SeePath finds tangdown:참조 paths of no known class (GRAMMAR.md): a
// Go package logical path (tangstd/<pkg>, tangdown/<pkg> or a path under
// backend.module), a yongol built-in package, a user code package
// internal/<path> (specs/internal, every step an import path element),
// or — in a flow document only — the resource documents' package "..".
func tg22SeePath(d *Document) []finding {
	var out []finding
	for _, s := range d.AST.Sees {
		cls := pathClass(s.Package)
		if cls == classDoc && d.servicesRoot != "" {
			dest := filepath.Join(filepath.Dir(d.Path), filepath.FromSlash(s.Package))
			rel, err := filepath.Rel(d.servicesRoot, dest)
			if err != nil || !filepath.IsLocal(rel) {
				cls = classBad
			}
		}
		if cls == classBad || (cls == classDoc && d.Kind != KindFlow) {
			out = append(out, finding{At: orLine(s.PackageSpan, s.Line), Message: fmt.Sprintf("reference path %q of %q is not a Go package logical path (tangstd/<pkg>, tangdown/<pkg> or a path under backend.module), a yongol built-in package, a user code package internal/<path> or (in a flow document) a relative TANGDOWN package within services/", s.Package, s.Alias), Advice: "See GRAMMAR.md for the yongol built-in packages; user code under specs/internal is referenced as internal/<path>, reference TANGDOWN packages inside services/ by relative path"})
		}
	}
	return out
}

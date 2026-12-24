//ff:func feature=orchestrator type=util control=iteration dimension=2
//ff:what bindHosts — 참조한 공통·소비자 Go 패키지의 Funcs와 모듈을 연결한다
package yongol

import (
	"maps"
	"path/filepath"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func (fs *Fullstack) bindHosts(a *App, roots, local map[string]string) {
	if a.Services == nil {
		return
	}
	if fs.HostModules == nil {
		fs.HostModules = map[string]string{}
	}
	imports := maps.Clone(local)
	for _, d := range a.Services.Docs {
		if d.AST == nil {
			continue
		}
		if len(d.AST.Sees) == 0 {
			continue
		}
		for _, s := range d.AST.Sees {
			prefix, path, _ := strings.Cut(s.Package, "/")
			if strings.Contains(prefix, ".") && !strings.HasPrefix(prefix, ".") {
				if err := fs.bindExternal(filepath.Dir(d.Path), s.Package); err != nil {
					fs.ParseDiagnostics = append(fs.ParseDiagnostics, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: d.Path, Line: s.Line}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeFuncs, Message: err.Error()})
				}
				continue
			}
			root, ok := roots[prefix]
			// OCR is an optional local host. Resolve it only for projects using it.
			if prefix == "tangocr" && strings.HasPrefix(path, "pkg/") {
				root = optionalHostDir("tangocr")
				ok = root != ""
			}
			if (!ok && prefix != "consumer") || !strings.HasPrefix(path, "pkg/") {
				continue
			}
			if _, done := imports[s.Package]; !done && prefix != "consumer" {
				imports[s.Package] = fs.registerHost(root, path, s.Package)
			}
			if imports[s.Package] == "" {
				fs.ParseDiagnostics = append(fs.ParseDiagnostics, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: d.Path, Line: s.Line}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeFuncs, Message: "cannot resolve local Go package " + s.Package})
				continue
			}
			if d.Imports == nil {
				d.Imports = map[string]string{}
			}
			d.Imports[s.Alias] = imports[s.Package]
		}
	}
}

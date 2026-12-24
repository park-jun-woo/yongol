//ff:func feature=orchestrator type=parser control=iteration dimension=2
//ff:what readAppHosts — 앱의 custom/pkg를 생성 모듈의 pkg로 연결하고 앱 간 패키지 충돌을 검사한다
package yongol

import (
	"os"
	"path"
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func (fs *Fullstack) readAppHosts(app, module string, local map[string]string) {
	dir := filepath.Join(app, "custom", "pkg")
	if _, err := os.Stat(dir); os.IsNotExist(err) {
		return
	}
	pkgs, ds := custom.ParseDir(dir)
	for _, d := range ds {
		fs.addHostDiagnostic(d)
	}
	for _, p := range pkgs {
		rel, err := filepath.Rel(dir, p.Dir)
		if err != nil || !filepath.IsLocal(rel) {
			continue
		}
		// The destination does not depend on the go.mod above the specification.
		pkg := path.Join("pkg", filepath.ToSlash(rel))
		p.Path = "consumer/" + pkg
		if _, ok := local[p.Path]; ok {
			fs.ParseDiagnostics = append(fs.ParseDiagnostics, diagnostic.Diagnostic{Pos: diagnostic.Pos{File: p.Dir}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: tangdown.CodeFuncs, Message: "multiple apps define backend package " + pkg})
			continue
		}
		local[p.Path] = module + "/" + pkg
		fs.Custom = append(fs.Custom, p)
		fs.linkOptionalHosts(p)
	}
}

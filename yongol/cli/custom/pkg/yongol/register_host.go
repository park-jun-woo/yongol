//ff:func feature=orchestrator type=util control=sequence
//ff:what registerHost — 로컬 모듈 경로를 패키지 레지스트리와 대조한다
package yongol

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/tangine/tangcore/go/pkg/custom"
)

func (fs *Fullstack) registerHost(root, path, key string) string {
	abs, err := filepath.Abs(root)
	if err != nil || filepath.Clean(path) != path || !filepath.IsLocal(path) {
		return ""
	}
	if _, err := os.Stat(filepath.Join(abs, "go.mod")); err != nil {
		return ""
	}
	dir := filepath.Join(abs, path)
	pkgs, ds := custom.ParseDir(dir)
	// Imported libraries may perform I/O. Only the package and registry contracts apply.
	for _, d := range ds {
		if filepath.Dir(d.File) != dir {
			continue
		}
		fs.addHostDiagnostic(d)
	}
	if len(pkgs) == 0 || pkgs[0].Dir != dir {
		return ""
	}
	p := pkgs[0]
	mod, ok := strings.CutSuffix(p.Path, "/"+path)
	if !ok || mod == "" || strings.ContainsAny(mod, " \t\r\n") {
		return ""
	}
	if prev := fs.HostModules[mod]; prev != "" && prev != abs {
		return ""
	}
	fs.HostModules[mod] = abs
	full := p.Path
	p.Path = key
	fs.Custom = append(fs.Custom, p)
	return full
}

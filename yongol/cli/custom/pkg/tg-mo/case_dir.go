//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what caseDir — 문서에서 쓴 사안 참조(별칭 없음 또는 별칭)가 가리키는 폴더(.. 아닌 다른 패키지면 없음)
package tgmo

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// caseDir returns the folder whose documents hold a case referenced from
// d: d's own folder without an alias, the parent folder for an alias of
// d's tangdown:참조 whose path is "..". Any other alias names another
// package, and caseDir reports false.
func caseDir(d *tangdown.Document, alias string) (string, bool) {
	dir := filepath.Dir(d.Path)
	if alias == "" {
		return dir, true
	}
	for _, s := range d.AST.Sees {
		if s.Alias == alias && s.Package == ".." {
			return filepath.Dir(dir), true
		}
	}
	return "", false
}

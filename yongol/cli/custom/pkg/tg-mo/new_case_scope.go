//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what newCaseScope — 파싱된 문서를 폴더별로 묶는다
package tgmo

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

// newCaseScope groups the documents of s that parsed by folder.
func newCaseScope(s *tangdown.Set) caseScope {
	out := caseScope{}
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		dir := filepath.Dir(d.Path)
		out[dir] = append(out[dir], d)
	}
	return out
}

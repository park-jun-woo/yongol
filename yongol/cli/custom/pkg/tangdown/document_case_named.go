//go:build ignore

// 지울 파일: YGV-024 은퇴(403 거절을 권한 관문으로 묶지 않는다, 2026-12-05 사용자 승인 B9). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.caseNamed — 이름으로 사안을 찾는다
package tangdown

import "github.com/tangine/tangcore/go/pkg/ast"

// caseNamed returns the first case of d named name.
func (d *Document) caseNamed(name string) (*ast.Case, bool) {
	for i := range d.AST.Cases {
		if d.AST.Cases[i].Name == name {
			return &d.AST.Cases[i], true
		}
	}
	return nil, false
}

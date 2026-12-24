//go:build ignore

// 지울 파일: YGV-030 은퇴(판정 대상 사안은 tangdown 패키지 검사가 TGV-009·TGV-028로 알린다, 2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-030 — 흐름 문서가 판정하는 자원 문서나 그 사안이 없다
package tangdown

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkingTargetDiags finds cross-document checks whose resource document
// or case does not exist in the set (YGV-030). tangdown checks references
// inside one document only.
func (s *Set) checkingTargetDiags() []diagnostic.Diagnostic {
	cases := s.resourceCases()
	var out []diagnostic.Diagnostic
	for _, c := range s.Checks() {
		if c.Table == "" {
			continue
		}
		msg := ""
		if cases[c.Table] == nil {
			msg = fmt.Sprintf("check %q: resource document %q does not exist", c.Node, c.Table)
		} else if !cases[c.Table][c.Target] {
			msg = fmt.Sprintf("check %q: resource document %q has no case %q", c.Node, c.Table, c.Target)
		}
		if msg != "" {
			out = append(out, diagnostic.Diagnostic{Pos: c.Pos, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeCheckingTarget, Message: msg, Advice: "Add the case to services/<table>.md or fix the name"})
		}
	}
	return out
}

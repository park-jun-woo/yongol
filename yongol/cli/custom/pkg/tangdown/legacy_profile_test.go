//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what legacyDocument — 이전 프로파일 회귀 자료. 파싱된 문서 하나에 프로파일 단독 규칙(YGV-*)을 돌린다(tangdown 범용 검사는 Check의 패키지 검사)
package tangdown

import (
	"github.com/park-jun-woo/yongol/pkg/ground"
	"github.com/park-jun-woo/yongol/pkg/internal/check"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// legacyDocument runs every single-document profile rule on d, in position
// order. tangdown's own checks need the document's package and run in Check
// (packageDiags). A rule's
// level comes from the kind letter of its code. A document whose
// parse failed (nil AST) gives no diagnostics: its TGP
// diagnostics already say why.
func legacyDocument(d *Document) []diagnostic.Diagnostic {
	if d.AST == nil {
		return nil
	}
	return ground.Evaluate(check.InspectRules, rules, true, func(r rule) []diagnostic.Diagnostic {
		var out []diagnostic.Diagnostic
		level, _ := diagnostic.CodeLevel(r.ID)
		for _, f := range r.Detect(d) {
			pos, end := d.at(f.At)
			out = append(out, diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: level, Code: r.ID, Message: f.Message, Advice: f.Advice})
		}
		return out
	})
}

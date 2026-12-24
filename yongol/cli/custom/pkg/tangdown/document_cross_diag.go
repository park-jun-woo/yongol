//ff:func feature=tangdown type=util control=sequence
//ff:what Document.crossDiag — features 교차 검사 진단 하나를 문서 d의 위치 s에 만든다
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// crossDiag is one check diagnostic of a features cross check (YGV-036..
// 039) at s in d.
func (d *Document) crossDiag(code string, s ast.Span, msg, advice string) diagnostic.Diagnostic {
	pos, end := d.at(s)
	return diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: code, Message: msg, Advice: advice}
}

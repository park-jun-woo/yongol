//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what Document.tangdownDiags — tangdown 파서 오류(diag.FromError: TGP-NNN, 줄·열)를 진단 목록으로 옮긴다(코드 없는 오류는 YGP-004)
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/diag"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// tangdownDiags converts the error of tangdown's codec into one parse diagnostic
// per tangdown diagnostic it carries (diag.FromError), with tangdown's code,
// line, column and message (tangdownDiag). An error that carries no tangdown
// diagnostic is one YGP-004 at the file with its text.
func (d *Document) tangdownDiags(err error) []diagnostic.Diagnostic {
	list, ok := diag.FromError(err)
	if !ok {
		return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: d.Path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: CodeTangdownCodec, Message: err.Error()}}
	}
	out := make([]diagnostic.Diagnostic, 0, len(list))
	for _, x := range list {
		out = append(out, tangdownDiag(x, d.Source, diagnostic.PhaseParse))
	}
	return out
}

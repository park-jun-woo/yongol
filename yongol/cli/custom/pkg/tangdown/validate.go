//go:build ignore

// 지울 파일: tangdown 범용 검사를 문서 하나(validate.Validate·Lint)가 아니라 패키지 검사(registry.DiagnosePackage, Set.packageDiags)로 돌린다(2026-12-05 TANGDOWN 패키지 이행). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Validate — tangdown 범용 검사(validate.Validate, validate.Lint)를 돌려 TGV/TGL 진단으로 옮긴다
package tangdown

import (
	"strings"

	"github.com/tangine/tangcore/go/pkg/validate"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// Validate runs tangdown's generic checks on a parsed document: every
// validate.Validate violation is a TGV check diagnostic and
// every validate.Lint warning a TGL lint diagnostic, tangdown's
// message kept. d.AST must not be nil.
func Validate(d *Document) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	if err := validate.Validate(d.AST); err != nil {
		out = d.tangdownDiags(err, CodeTangdownValidate, diagnostic.PhaseValidate, diagnostic.LevelCheck)
	}
	for _, w := range validate.Lint(d.AST) {
		line, msg := d.splitLocated(w)
		msg = strings.TrimPrefix(msg, "warning: ")
		out = append(out, diagnostic.Diagnostic{Pos: d.pos(line), Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: CodeTangdownLint, Message: msg})
	}
	return out
}

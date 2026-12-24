//ff:func feature=tangdown type=util control=sequence
//ff:what validateDiag — 위치 하나에 검증 단계 진단을 만든다(수준은 코드의 V·L에서)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// validateDiag is one validate-phase diagnostic of code at pos; its level
// follows the code (YG…V check, YG…L lint).
func validateDiag(pos diagnostic.Pos, code, msg, advice string) diagnostic.Diagnostic {
	level, _ := diagnostic.CodeLevel(code)
	return diagnostic.Diagnostic{Pos: pos, Phase: diagnostic.PhaseValidate, Level: level, Code: code, Message: msg, Advice: advice}
}

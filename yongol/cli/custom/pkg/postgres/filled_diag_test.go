//ff:func feature=postgres type=test-helper control=sequence
//ff:what filledDiag — 시험용: 기대 진단(위치·코드·메시지)에 코드 글자가 정하는 수준(P·V check, L lint)·단계(P→parse, V·L→validate)를 채운다
package postgres

import (
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// filledDiag fills the Level and Phase an expected diagnostic must carry,
// so the expectations written before the move to the shared diagnostic (position,
// code, message) stay as they were. Level is check for P and V codes,
// lint for L codes; Phase is validate for V and L codes, parse for P codes.
func filledDiag(d diagnostic.Diagnostic) diagnostic.Diagnostic {
	d.Level = diagnostic.LevelCheck
	d.Phase = diagnostic.PhaseParse
	if strings.Contains(d.Code, "L-") {
		d.Level = diagnostic.LevelLint
	}
	if strings.Contains(d.Code, "V-") || strings.Contains(d.Code, "L-") {
		d.Phase = diagnostic.PhaseValidate
	}
	return d
}

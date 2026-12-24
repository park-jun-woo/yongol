//ff:func feature=postgres type=util control=sequence
//ff:what newDiagnostic — 위치·코드·메시지로 진단 하나를 만들고 코드 글자에서 수준(P·V check, L lint)·단계(P→parse, V·L→validate)를 채운다
package postgres

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// newDiagnostic builds the diagnostic every DDL and query rule reports.
// Level follows the kind letter of code (diagnostic.CodeLevel); Phase is
// validate for V and L codes (PGV, PGL, MOV, MOL: checks of the parsed
// tables and queries) and parse for every other code (PGP, MOP: reading
// one file).
func newDiagnostic(pos diagnostic.Pos, code, message string) diagnostic.Diagnostic {
	level, _ := diagnostic.CodeLevel(code)
	phase := diagnostic.PhaseParse
	if len(code) > 2 && (code[2] == 'V' || code[2] == 'L') {
		phase = diagnostic.PhaseValidate
	}
	return diagnostic.Diagnostic{Pos: pos, Phase: phase, Level: level, Code: code, Message: message}
}

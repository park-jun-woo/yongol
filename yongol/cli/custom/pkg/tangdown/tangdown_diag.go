//ff:func feature=tangdown type=util control=sequence
//ff:what tangdownDiag — tangdown 진단 하나(TGP/TGV/TGL-NNN)에 없는 것을 채운다: 단계, 열(없으면 줄의 첫 비공백 바이트), 고치는 법(tangdown DIAGNOSTICS.ko.md 안내)
package tangdown

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// tangdownDiag fills what tangdown leaves empty in its diagnostic x of the
// source src: phase, the column and the advice. The code (TGP-NNN, TGV-NNN,
// TGL-NNN), message, level and end stay tangdown's.
// The column is tangdown's; when tangdown gives none it is the first non-blank
// byte of the line (as the profile rules report). These codes are not in
// codes.yaml, so the advice points to tangdown's own list of them.
func tangdownDiag(x diagnostic.Diagnostic, src []byte, phase diagnostic.Phase) diagnostic.Diagnostic {
	if x.Col == 0 {
		x.Col = lineCol(src, x.Line)
	}
	x.Phase = phase
	x.Advice = "See " + x.Code + " in the tangdown repository DIAGNOSTICS.ko.md (grammar: TANGEUL.ko.md)"
	return x
}

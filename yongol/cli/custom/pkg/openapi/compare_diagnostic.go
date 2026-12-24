//ff:func feature=openapi type=util control=sequence
//ff:what compareDiagnostic — 두 진단의 순서(파일, 줄, 열, 코드, 메시지)
package openapi

import "cmp"

// compareDiagnostic orders two diagnostics by file, line, column, code and
// message.
func compareDiagnostic(a, b Diagnostic) int {
	if c := cmp.Compare(a.File, b.File); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Line, b.Line); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Col, b.Col); c != 0 {
		return c
	}
	if c := cmp.Compare(a.Code, b.Code); c != 0 {
		return c
	}
	return cmp.Compare(a.Message, b.Message)
}

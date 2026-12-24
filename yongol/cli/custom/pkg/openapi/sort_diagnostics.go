//ff:func feature=openapi type=util control=sequence
//ff:what sortDiagnostics — 진단을 파일·줄·열·코드·메시지 순으로 정렬한다
package openapi

import "slices"

// sortDiagnostics orders diagnostics deterministically: file, line,
// column, code, then message.
func sortDiagnostics(ds []Diagnostic) []Diagnostic {
	slices.SortStableFunc(ds, compareDiagnostic)
	return ds
}

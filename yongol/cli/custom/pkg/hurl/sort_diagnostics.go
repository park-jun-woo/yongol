//ff:func feature=hurl type=util control=sequence
//ff:what sortDiagnostics — 진단을 파일·줄·열·코드 순으로 정렬하고 똑같은 진단은 하나로
package hurl

import (
	"slices"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// sortDiagnostics orders diagnostics by file, line, column and code,
// keeping the original order of equal ones, and drops exact repeats (a
// template read again after backtracking reports its ignored text again).
func sortDiagnostics(diags []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	diagnostic.Sort(diags)
	return slices.CompactFunc(diags, diagnostic.Equal)
}

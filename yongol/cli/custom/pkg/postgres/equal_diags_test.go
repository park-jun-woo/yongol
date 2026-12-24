//ff:func feature=postgres type=test-helper control=sequence
//ff:what equalDiags — 시험용: 두 진단 목록이 순서대로 모든 필드가 같은가(diagnostic.Equal)
package postgres

import (
	"slices"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// equalDiags compares two diagnostic lists element by element with
// diagnostic.Equal (Diagnostic holds a slice, so == does not compile).
func equalDiags(a, b []diagnostic.Diagnostic) bool {
	return slices.EqualFunc(a, b, diagnostic.Equal)
}

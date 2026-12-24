//ff:func feature=openapi type=util control=sequence
//ff:what orderDiagnostics — 진단을 diagnostic.Compare(파일·줄·열·코드) 다음 메시지 순으로 정렬한다
package openapi

import (
	"cmp"
	"slices"
	"strings"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// orderDiagnostics orders diagnostics deterministically: file, line,
// column and code (diagnostic.Compare), then message.
func orderDiagnostics(ds []diagnostic.Diagnostic) []diagnostic.Diagnostic {
	slices.SortStableFunc(ds, func(a, b diagnostic.Diagnostic) int {
		return cmp.Or(diagnostic.Compare(a, b), strings.Compare(a.Message, b.Message))
	})
	return ds
}

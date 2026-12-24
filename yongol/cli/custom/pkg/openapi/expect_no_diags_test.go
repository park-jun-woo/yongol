//ff:func feature=openapi type=test-helper control=sequence
//ff:what expectNoDiags — 진단이 하나라도 있으면 이름과 함께 실패로 적는다
package openapi

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// expectNoDiags fails the test when ds is not empty.
func expectNoDiags(t *testing.T, name string, ds []diagnostic.Diagnostic) {
	t.Helper()
	if len(ds) != 0 {
		t.Errorf("%s: diagnostics %v", name, ds)
	}
}

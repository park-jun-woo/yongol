//ff:func feature=cli type=test control=sequence
//ff:what withCode 시험 — 그 코드의 진단만 남긴다
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestWithCode(t *testing.T) {
	diags := []diagnostic.Diagnostic{{Code: "MFV-001"}, {Code: "MFV-060"}, {Code: "MFV-060", Message: "b"}}
	if got := withCode(diags, "MFV-060"); len(got) != 2 || got[1].Message != "b" {
		t.Errorf("%v", got)
	}
	if got := withCode(diags, "MFV-999"); got != nil {
		t.Errorf("%v", got)
	}
}

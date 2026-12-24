//ff:func feature=cli type=test control=sequence
//ff:what printUsage — 진단마다 한 줄과 그 YGC 코드의 fix 줄, 요약 줄 없음
package cli

import (
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestPrintUsage(t *testing.T) {
	var b strings.Builder
	printUsage(&b, []diagnostic.Diagnostic{usageDiag(CodeUnknownCommand, "a"), usageDiag(CodeUnknownCode, "b")})
	fixes := codeFixes()
	if want := "yongl:0:0: YGC-001 [check]: a\n  fix: " + fixes[CodeUnknownCommand] + "\nyongl:0:0: YGC-003 [check]: b\n  fix: " + fixes[CodeUnknownCode] + "\n"; b.String() != want {
		t.Errorf("got %q, want %q", b.String(), want)
	}
}

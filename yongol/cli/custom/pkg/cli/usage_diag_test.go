//ff:func feature=cli type=test control=sequence
//ff:what usageDiag — 파일 자리에 yongl, check·parse 수준의 YGC 진단, 문자열 꼴
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestUsageDiag(t *testing.T) {
	got := usageDiag(CodeArguments, "yongl hurl check: want one PATH, got 0")
	want := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "yongl"}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: "YGC-002", Message: "yongl hurl check: want one PATH, got 0"}
	if !diagnostic.Equal(got, want) || got.String() != "yongl:0:0: YGC-002 [check]: yongl hurl check: want one PATH, got 0" {
		t.Errorf("got %+v %q", got, got.String())
	}
}

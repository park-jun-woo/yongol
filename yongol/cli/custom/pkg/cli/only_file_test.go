//ff:func feature=cli type=test control=sequence
//ff:what onlyFile — 빈 file은 모두, 아니면 그 파일 진단만(경로 정리 후 비교)
package cli

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestOnlyFile(t *testing.T) {
	diags := []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: "a/./x.md"}}, {Pos: diagnostic.Pos{File: "a/y.md"}}}
	if got := onlyFile(diags, ""); len(got) != 2 {
		t.Errorf("all: %v", got)
	}
	if got := onlyFile(diags, "a/x.md"); len(got) != 1 || got[0].File != "a/./x.md" {
		t.Errorf("one: %v", got)
	}
}

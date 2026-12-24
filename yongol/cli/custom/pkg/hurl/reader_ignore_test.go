//ff:func feature=hurl type=test control=sequence
//ff:what reader.ignore — 위치·HUP-003·check 수준·문구의 진단을 차례로 쌓고, 같은 목록을 쓰는 reader와 공유
package hurl

import (
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestReaderIgnore(t *testing.T) {
	ignored := &[]diagnostic.Diagnostic{}
	r := newReader("x", diagnostic.Pos{File: "t.hurl", Line: 1, Col: 1}, ignored)
	sub := newReader("y", diagnostic.Pos{File: "t.hurl", Line: 4, Col: 9}, ignored)
	r.ignore(diagnostic.Pos{File: "t.hurl", Line: 2, Col: 3}, "first")
	sub.ignore(sub.here(), "second")
	if len(*ignored) != 2 {
		t.Fatalf("ignored = %v; want 2 diagnostics", *ignored)
	}
	want0 := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.hurl", Line: 2, Col: 3}, Phase: diagnostic.PhaseParse, Code: "HUP-003", Level: diagnostic.LevelCheck, Message: "first"}
	want1 := diagnostic.Diagnostic{Pos: diagnostic.Pos{File: "t.hurl", Line: 4, Col: 9}, Phase: diagnostic.PhaseParse, Code: "HUP-003", Level: diagnostic.LevelCheck, Message: "second"}
	if !diagnostic.Equal((*ignored)[0], want0) {
		t.Errorf("ignored[0] = %v; want %v", (*ignored)[0], want0)
	}
	if !diagnostic.Equal((*ignored)[1], want1) {
		t.Errorf("ignored[1] = %v; want %v", (*ignored)[1], want1)
	}
	if r.idx != 0 || sub.idx != 0 {
		t.Errorf("ignore moved the cursor: idx %d, %d; want 0, 0", r.idx, sub.idx)
	}
}

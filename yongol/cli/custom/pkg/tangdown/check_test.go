//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what Check — 옮겨 쓴 예제(zenflow, gozhip)는 진단 0, 문서 단독 진단과 문서 사이 YGV-030·YGV-031을 위치 순으로 모은다
package tangdown

import (
	"path/filepath"
	"testing"
)

func TestCheck(t *testing.T) {
	for _, specs := range []string{"testdata/zenflow", "testdata/gozhip"} {
		set, diags := ParseDir(specs, "ko")
		if len(set.Docs) == 0 || len(diags) != 0 {
			t.Fatalf("%s: %d docs, parse diags %v", specs, len(set.Docs), diags)
		}
		if got := Check(set); len(got) != 0 {
			t.Errorf("%s: check diags %v", specs, got)
		}
	}
	if got := Check(&Set{}); got != nil {
		t.Errorf("empty set = %v", got)
	}
	specs := t.TempDir()
	root := filepath.Join(specs, ServicesDir)
	infraWrite(t, filepath.Join(root, "a", "English.md"), "# x\n\n## tangdown:Subject\n- this document is `English`\n")
	infraWrite(t, filepath.Join(root, "a", "Op.md"), infraChecker())
	infraWrite(t, filepath.Join(root, "b", "Op.md"), infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"))
	infraWrite(t, filepath.Join(root, "things.md"), infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n"))
	set, diags := ParseDir(specs, "ko")
	if infraCodes(diags) != "3:TGP-002" || diags[0].Message != `unknown tangdown section: "Subject"` {
		t.Fatalf("parse diags = %v", diags)
	}
	got := Check(set)
	a, b := filepath.Join(root, "a", "Op.md"), filepath.Join(root, "b", "Op.md")
	want := []struct {
		file, code string
		line       int
	}{
		{a, "TGV-027", 19}, {a, "TGV-009", 22}, {a, "TGV-028", 23},
		{b, "TGL-005", 4}, {b, "TGV-002", 21},
	}
	if len(got) != len(want) {
		t.Fatalf("check diags = %s (%v)", infraCodes(got), got)
	}
	for i, w := range want {
		if got[i].File != w.file || got[i].Code != w.code || got[i].Line != w.line {
			t.Errorf("diag %d = %v, want %s:%d %s", i, got[i], w.file, w.line, w.code)
		}
	}
}

//ff:func feature=tangdown type=test control=sequence
//ff:what Set.packageDiags — services와 feature 폴더마다 tangdown 패키지 검사를 돌려 TGV/TGL-NNN을 옮긴다(..의 없는 사안 TGV-009, 패키지 이름 TGL-005, yongol이 못 파싱한 문서는 빼고)
package tangdown

import (
	"path/filepath"
	"strings"
	"testing"
)

func TestSetPackageDiags(t *testing.T) {
	specs := t.TempDir()
	root := filepath.Join(specs, ServicesDir)
	infraWrite(t, filepath.Join(root, "things.md"), infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n"))
	infraWrite(t, filepath.Join(root, "a", "Op.md"), infraFlow("- `가` 의 경우에\n  1. `읽기` 는 `자원`.`없는 권한` 판정 쓰는 일반 규칙이다\n"))
	infraWrite(t, filepath.Join(root, "a", "En.md"), "# x\n\n## tangdown:Subject\n- this document is `En` of `a`\n\n## tangdown:Cases\n- in case of `go`\n  1. `step` is a general rule\n")
	infraWrite(t, filepath.Join(root, "b", "Op.md"), strings.Replace(infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"), "`a` 의 `Op`", "`b` 의 `Op`", 1))
	set, diags := ParseDir(specs, "ko")
	if infraCodes(diags) != "3:TGP-002" {
		t.Fatalf("parse diags = %v", diags)
	}
	got := set.packageDiags()
	if infraCodes(got) != "20:TGV-009" || got[0].File != filepath.Join(root, "a", "Op.md") || got[0].Col == 0 {
		t.Errorf("package diags = %s (%v)", infraCodes(got), got)
	}
	if got := (&Set{}).packageDiags(); got != nil {
		t.Errorf("empty set = %v", got)
	}
}

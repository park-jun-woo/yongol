//ff:func feature=tangdown type=test control=sequence
//ff:what ParseDir — services 없으면 빈 Set, 못 읽는 디렉터리마다 그 경로에 YGP-001, 배치 밖은 YGP-002, 나머지는 모두 파싱
package tangdown

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestParseDir(t *testing.T) {
	empty := t.TempDir()
	if set, diags := ParseDir(empty, "ko"); set == nil || len(set.Docs) != 0 || diags != nil {
		t.Errorf("no rules = %+v, %v", set, diags)
	}
	notDir := t.TempDir()
	infraWrite(t, filepath.Join(notDir, ServicesDir), "not a directory")
	set, diags := ParseDir(notDir, "ko")
	if len(set.Docs) != 0 || infraCodes(diags) != "0:"+CodeRead || diags[0].File != filepath.Join(notDir, ServicesDir) {
		t.Errorf("rules is a file = %+v, %v", set, diags)
	}
	specs := t.TempDir()
	root := filepath.Join(specs, ServicesDir)
	infraWrite(t, filepath.Join(root, "a", "b", "c.txt"), "")
	infraWrite(t, filepath.Join(root, "feat", "Op.md"), infraFlow("- `가` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"))
	infraWrite(t, filepath.Join(root, "notes.txt"), "")
	infraWrite(t, filepath.Join(root, "things.md"), infraThings("- `읽기 권한` 의 경우에\n  1. `관리자` 는 일반 규칙이다\n"))
	locked := filepath.Join(root, "feat0")
	if err := os.Mkdir(locked, 0o000); err != nil {
		t.Fatal(err)
	}
	defer os.Chmod(locked, 0o755)
	set, diags = ParseDir(specs, "ko")
	if runtime.GOOS != "windows" {
		if len(diags) == 0 || diags[0].Code != CodeRead || diags[0].File != locked || diags[0].Message != "open "+locked+": permission denied" {
			t.Fatalf("locked directory = %v", diags)
		}
		diags = diags[1:]
	}
	if got := infraCodes(diags); got != "0:"+CodeLayout+" 0:"+CodeLayout {
		t.Fatalf("diags = %s (%v)", got, diags)
	}
	if diags[0].File != filepath.Join(root, "a", "b", "c.txt") || diags[1].File != filepath.Join(root, "notes.txt") {
		t.Errorf("diag files = %v", diags)
	}
	if len(set.Docs) != 2 || set.Docs[0].Kind != KindFlow || set.Docs[1].Kind != KindResource || set.Docs[1].AST.Subject != "things" {
		t.Errorf("docs = %+v", set.Docs)
	}
}

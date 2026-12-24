//ff:func feature=style type=test control=sequence
//ff:what Build 시험 — 임시 폴더를 만들 수 없으면(TMPDIR가 없는 폴더) 앱 시트에 CSV-012 하나
package style

import (
	"path/filepath"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestBuildTmpdir(t *testing.T) {
	set := bdSet(t, "@import \"tailwindcss\";\n")
	cli := bdFakeCLI(t, "")
	t.Setenv("TMPDIR", filepath.Join(t.TempDir(), "missing"))
	got := Build(set, Tailwind{CLI: cli})
	expectDiags(t, got, "CSV-012 0:0")
	if got[0].File != set.Shared.File || got[0].Level != diagnostic.LevelCheck {
		t.Errorf("diagnostic %+v", got[0])
	}
	bdMessage(t, got, 0, "missing: no such file or directory")
}

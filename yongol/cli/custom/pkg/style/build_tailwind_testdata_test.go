//ff:func feature=style type=test control=iteration dimension=1
//ff:what Build 시험(실제 Tailwind CLI, YONGOL_TAILWIND_CLI) — testdata 네 앱 폴더가 모두 빌드 진단 없이 빌드된다
package style

import (
	"path/filepath"
	"testing"
)

func TestBuildTailwindTestdata(t *testing.T) {
	tw := bdTailwind(t)
	for _, name := range []string{"legacy-manual", "nisabit-design", "nisabit-v3", "nisabit-web"} {
		set, diags := ParseDir(filepath.Join("testdata", name), Layout{})
		expectDiags(t, diags)
		if got := Build(set, tw); len(got) != 0 {
			t.Errorf("%s: %v", name, got)
		}
	}
}

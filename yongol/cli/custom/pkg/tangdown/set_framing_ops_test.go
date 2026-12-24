//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what FramingOps — yongol/async의 Frames를 직접 또는 다른 업무를 거쳐 부르는 업무만 고른다. 이름만 같은 다른 패키지의 함수는 아니다
package tangdown

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFramingOps(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"services/link/Serve.md": "# a\n\n## tangdown:주제\n- 이 문서는 `link` 의 `Serve` 이다\n\n## tangdown:참조\n- `메시지` 는 `yongol/async` 에서 참조한다\n\n## tangdown:업무\n- `Serve` 를 한다면\n  1. {address: \"/ws\"} 로 `메시지`.`Frames` 해서 {receive: 맥락[\"receive\"]} 에 쓴다\n",
		"services/link/Near.md":  "# b\n\n## tangdown:주제\n- 이 문서는 `link` 의 `Near` 이다\n\n## tangdown:업무\n- `Near` 를 한다면\n  1. `Serve` 한다\n",
		"services/link/Other.md": "# c\n\n## tangdown:주제\n- 이 문서는 `link` 의 `Other` 이다\n\n## tangdown:참조\n- `메시지` 는 `internal/async` 에서 참조한다\n\n## tangdown:업무\n- `Other` 를 한다면\n  1. `메시지`.`Frames` 한다\n",
	} {
		path := filepath.Join(dir, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(src), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	s, diags := ParseDir(dir, "ko")
	if len(diags) > 0 {
		t.Fatal(diags)
	}
	if got := slices.Sorted(maps.Keys(s.FramingOps())); !slices.Equal(got, []string{"Near", "Serve"}) {
		t.Errorf("operations: %v", got)
	}
}

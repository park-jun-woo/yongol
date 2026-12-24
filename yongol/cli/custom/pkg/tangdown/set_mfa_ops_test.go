//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what MFAOps·MissingMFACalls — yongol/mfa의 do를 직접 또는 다른 업무를 거쳐 부르는 업무, 아무도 부르지 않는 필수 do, 이름만 같은 다른 패키지의 함수
package tangdown

import (
	"maps"
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestMFAOps(t *testing.T) {
	dir := t.TempDir()
	for name, src := range map[string]string{
		"services/auth/Verify.md": "# a\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `Check` 이다\n\n## tangdown:참조\n- `둘째` 는 `yongol/mfa` 에서 참조한다\n\n## tangdown:업무\n- `Check` 를 한다면\n  1. {claims: 맥락[\"current-claim\"], code: \"1\"} 로 `둘째`.`Verify` 해서 {failed: 맥락[\"failed\"]} 에 쓴다\n",
		"services/auth/Near.md":   "# b\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `Near` 이다\n\n## tangdown:업무\n- `Near` 를 한다면\n  1. `Check` 한다\n",
		"services/auth/Other.md":  "# c\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `Other` 이다\n\n## tangdown:참조\n- `둘째` 는 `internal/mfa` 에서 참조한다\n\n## tangdown:업무\n- `Other` 를 한다면\n  1. `둘째`.`Verify` 한다\n",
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
	if got := slices.Sorted(maps.Keys(s.MFAOps("Verify", "UseBackupCode"))); !slices.Equal(got, []string{"Check", "Near"}) {
		t.Errorf("operations: %v", got)
	}
	if got := s.MFAOps("Start"); len(got) != 0 {
		t.Errorf("Start: %v", got)
	}
	if got := MissingMFACalls([]*Set{nil, s}); !slices.Equal(got, []string{"Next", "Start", "Confirm", "UseBackupCode"}) {
		t.Errorf("missing: %v", got)
	}
}

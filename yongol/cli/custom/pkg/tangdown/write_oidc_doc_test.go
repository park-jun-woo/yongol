//ff:func feature=tangdown type=test-helper control=sequence
//ff:what writeOIDCDoc — yongol/oidc의 do 하나를 부르는 업무 문서만 있는 app 폴더
package tangdown

import (
	"os"
	"path/filepath"
	"testing"
)

func writeOIDCDoc(t *testing.T, do string) string {
	t.Helper()
	dir := t.TempDir()
	file := filepath.Join(dir, "services", "auth", "Back.md")
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		t.Fatal(err)
	}
	src := "# a\n\n## tangdown:주제\n- 이 문서는 `auth` 의 `Back` 이다\n\n## tangdown:참조\n- `외부` 는 `yongol/oidc` 에서 참조한다\n\n## tangdown:업무\n- `Back` 을 한다면\n  1. {code: 맥락[\"request\"][\"code\"], state: 맥락[\"request\"][\"state\"]} 로 `외부`.`" + do + "` 해서 {identity: 맥락[\"who\"]} 에 쓴다\n"
	if err := os.WriteFile(file, []byte(src), 0o600); err != nil {
		t.Fatal(err)
	}
	return dir
}

//ff:func feature=generate type=test control=iteration dimension=1
//ff:what mirrorTests 시험 — app마다 .hurl만(대소문자 무관, 하위 폴더 포함) arts/tests/<app>에 복사하고 옛 파일은 남기며, tests/가 없는 app은 0, 쓸 수 없으면 오류
package generate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMirrorTests(t *testing.T) {
	specs := writeTree(t, map[string]string{
		"shop/tests/a.hurl": "GET x\n", "shop/tests/sub/B.HURL": "GET y\n", "shop/tests/note.md": "n",
		"admin/tests/a.hurl": "GET z\n",
		"tests/root.hurl":    "GET r\n",
	})
	arts := writeTree(t, map[string]string{"tests/old.hurl": "GET old\n", "blocked": "x"})
	n, err := mirrorTests(specs, arts, []string{"admin", "empty", "shop"})
	if err != nil || n != 3 {
		t.Fatalf("n %d, err %v", n, err)
	}
	for _, p := range []string{"tests/shop/a.hurl", "tests/shop/sub/B.HURL", "tests/admin/a.hurl", "tests/old.hurl"} {
		if _, err := os.Stat(filepath.Join(arts, p)); err != nil {
			t.Error(err)
		}
	}
	if got, _ := os.ReadFile(filepath.Join(arts, "tests/admin/a.hurl")); string(got) != "GET z\n" {
		t.Errorf("admin a.hurl: %q", got)
	}
	for _, p := range []string{"tests/shop/note.md", "tests/root.hurl", "tests/a.hurl"} {
		if _, err := os.Stat(filepath.Join(arts, p)); err == nil {
			t.Errorf("%s copied", p)
		}
	}
	if n, err := mirrorTests(t.TempDir(), arts, []string{"shop"}); n != 0 || err != nil {
		t.Fatalf("no tests/: %d %v", n, err)
	}
	if _, err := mirrorTests(specs, filepath.Join(arts, "blocked"), []string{"shop"}); err == nil {
		t.Fatal("arts under a file: want an error")
	}
}

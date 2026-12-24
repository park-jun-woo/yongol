//ff:func feature=manifest type=test control=sequence
//ff:what AppDirs — app 항목을 담은 바로 아래 폴더만, 이름 순(숨은 폴더·빈 폴더·다른 폴더 제외)
package manifest

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestAppDirs(t *testing.T) {
	dir := t.TempDir()
	for _, p := range []string{"public/api/openapi.yaml", "admin/style.css", "dbs/main/a.sql", "brand/logo.png", ".git/services/x", "shop/tests/a.hurl", "back/services/x.md"} {
		if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(p)), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(filepath.Join(dir, p), nil, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if got, want := AppDirs(dir), []string{"admin", "back", "public", "shop"}; !slices.Equal(got, want) {
		t.Errorf("AppDirs = %v, want %v", got, want)
	}
	if got := AppDirs(filepath.Join(dir, "missing")); got != nil {
		t.Errorf("missing dir: %v", got)
	}
}

//ff:func feature=generate type=test control=sequence
//ff:what featureDirs 시험 — models/ 아래 폴더만 이름 순으로("."으로 시작하는 폴더와 파일은 뺌), models/가 없으면 없음
package generate

import (
	"os"
	"path/filepath"
	"slices"
	"testing"
)

func TestFeatureDirs(t *testing.T) {
	dir := t.TempDir()
	if got := featureDirs(dir); got != nil {
		t.Fatalf("no models: %v", got)
	}
	for _, f := range []string{"post", "auth", ".git"} {
		if err := os.MkdirAll(filepath.Join(dir, "models", f), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	if err := os.WriteFile(filepath.Join(dir, "models", "README.md"), nil, 0o644); err != nil {
		t.Fatal(err)
	}
	if got, want := featureDirs(dir), []string{"models/auth", "models/post"}; !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

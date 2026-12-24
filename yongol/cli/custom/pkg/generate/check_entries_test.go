//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what checkEntries — socketSpecs의 명세를 생성해 백엔드에 want의 파일과 글이 있고 none의 파일이 없는지, 모듈이 vet을 통과하는지 본다
package generate

import (
	"path/filepath"
	"strings"
	"testing"
)

// checkEntries generates the project of socketSpecs and compares its
// backend: want maps a file to a text it has ("" = any), none lists files
// that must not exist.
func checkEntries(t *testing.T, manifest string, apps []string, want map[string]string, none []string) {
	t.Helper()
	fs, arts := socketSpecs(t, manifest, apps...)
	if err := Generate(fs, arts); err != nil {
		t.Fatal(err)
	}
	backend := filepath.Join(arts, "backend")
	got := readTree(t, backend)
	for file, text := range want {
		if src, ok := got[file]; !ok || !strings.Contains(src, text) {
			t.Errorf("%s: want %q in\n%s", file, text, src)
		}
	}
	for _, file := range none {
		if got[file] != "" {
			t.Errorf("unexpected %s", file)
		}
	}
	if !testing.Short() {
		goIn(t, backend, nil, "vet", "-mod=mod", "./...")
	}
}

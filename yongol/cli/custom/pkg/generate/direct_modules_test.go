//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what directModules — 폴더의 go.mod가 직접 require하는 모듈과 판
package generate

import (
	"os"
	"path/filepath"
	"testing"

	"golang.org/x/mod/modfile"
)

func directModules(t *testing.T, dir string) map[string]string {
	t.Helper()
	file := filepath.Join(dir, "go.mod")
	src, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	mod, err := modfile.Parse(file, src, nil)
	if err != nil {
		t.Fatal(err)
	}
	out := map[string]string{}
	for _, r := range mod.Require {
		if !r.Indirect {
			out[r.Mod.Path] = r.Mod.Version
		}
	}
	return out
}

//ff:func feature=generate type=test control=sequence
//ff:what moduleDirOf 시험 — 가장 가까운 go.mod 폴더, 디스크에 없는 경로는 ""
package generate

import (
	"path/filepath"
	"testing"
)

func TestModuleDirOf(t *testing.T) {
	root := writeTree(t, map[string]string{"go.mod": "module m\n", "a/b/x.go": "package b\n"})
	if got := moduleDirOf(filepath.Join(root, "a", "b", "x.go")); got != root {
		t.Errorf("got %q, want %q", got, root)
	}
	if got := moduleDirOf("github.com/x/y/pkg/z.go"); got != "" {
		t.Errorf("trimpath-like path: %q", got)
	}
}

//ff:func feature=cli type=test control=sequence
//ff:what specsRoot — 위로 올라가 manifest.yaml이 있는 가장 가까운 폴더, 없으면 ""(부모를 짐작하지 않는다)
package cli

import (
	"path/filepath"
	"testing"
)

func TestSpecsRoot(t *testing.T) {
	dir := writeTree(t, map[string]string{"manifest.yaml": goodManifest, "catalog/a/b.yaml": ""})
	if got := specsRoot(filepath.Join(dir, "catalog", "a", "b.yaml")); got != dir {
		t.Errorf("file: %q", got)
	}
	if got := specsRoot(filepath.Join(dir, "catalog") + "/"); got != dir {
		t.Errorf("folder: %q", got)
	}
	loose := writeTree(t, map[string]string{"x/features.yaml": ""})
	if got := specsRoot(filepath.Join(loose, "x", "features.yaml")); got != "" {
		t.Errorf("no manifest: %q", got)
	}
}

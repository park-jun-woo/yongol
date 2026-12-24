//ff:func feature=cli type=test control=iteration dimension=1
//ff:what clearArts — 없는 ARTS는 그대로, 있는 ARTS 폴더는 지운다. 파일, SPECS 자신·SPECS의 부모(링크로 가리켜도)는 지우지 않고 오류
package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestClearArts(t *testing.T) {
	root := writeTree(t, map[string]string{"specs/manifest.yaml": "", "arts/backend/go.mod": "module x\n", "file": "", "specs/nested/source.go": "keep", "unrelated/notes": "keep", "unknown/tests/foo.txt": "keep", "mixed/frontend/source.go": "keep"})
	specs := filepath.Join(root, "specs")
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(root, link); err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		arts, err string
	}{
		{filepath.Join(root, "missing"), ""},
		{filepath.Join(root, "file"), "not a directory"},
		{specs, "is the specs directory"},
		{specs + string(filepath.Separator) + ".", "is the specs directory"},
		{filepath.Join(specs, "nested"), "inside the specs"},
		{filepath.Join(link, "specs", "new", "child"), "inside the specs"},
		{filepath.Join(root, "unrelated"), "unrecognized"},
		{filepath.Join(root, "unknown"), "unrecognized"},
		{filepath.Join(root, "mixed"), "unrecognized"},
		{root, "or contains it"},
		{link, "or contains it"},
		{"/", "or contains it"},
		{filepath.Join(root, "arts"), ""},
	} {
		err := clearArts(specs, c.arts)
		if c.err == "" && err != nil || c.err != "" && (err == nil || !strings.Contains(err.Error(), c.err)) {
			t.Errorf("%s: %v, want %q", c.arts, err, c.err)
		}
	}
	if _, err := os.Stat(filepath.Join(root, "arts")); !os.IsNotExist(err) {
		t.Errorf("arts not removed: %v", err)
	}
	if !isFile(specs, "manifest.yaml") || !isFile(root, "file") {
		t.Error("specs or a refused path was touched")
	}
}

//ff:func feature=cli type=test control=sequence
//ff:what checkHurl — 폴더는 하위까지 전부, 파일은 하나
package cli

import (
	"path/filepath"
	"testing"
)

func TestCheckHurl(t *testing.T) {
	dir := writeTree(t, map[string]string{"a.hurl": goodHurl, "sub/b.hurl": "GET\n"})
	if diags := checkHurl(dir, true, checkOptions{}); len(diags) != 1 {
		t.Errorf("dir: %v", diags)
	}
	if diags := checkHurl(filepath.Join(dir, "a.hurl"), false, checkOptions{}); len(diags) != 0 {
		t.Errorf("file: %v", diags)
	}
}

//ff:func feature=cli type=test control=sequence
//ff:what checkSTML — 폴더는 전부, 파일은 그 파일 진단만, 파싱 실패면 검사 생략
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/stml"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckSTML(t *testing.T) {
	if diags := checkSTML(writeTree(t, goodFrontend), true, checkOptions{}); len(diags) != 0 {
		t.Errorf("dir: %v", diags)
	}
	dir := writeTree(t, map[string]string{"a.html": "<main><span></main>\n", "b.html": "<main></main>\n"})
	all := checkSTML(dir, true, checkOptions{})
	if diagnostic.Generable(all) {
		t.Errorf("parse: %v", all)
	}
	if diags := checkSTML(filepath.Join(dir, "b.html"), false, checkOptions{}); len(diags) != 0 {
		t.Errorf("file b: %v", diags)
	}
	if diags := checkSTML(filepath.Join(dir, "a.html"), false, checkOptions{}); len(diags) == 0 || diags[0].Code[:3] != stml.CodeSyntax[:3] {
		t.Errorf("file a: %v", diags)
	}
}

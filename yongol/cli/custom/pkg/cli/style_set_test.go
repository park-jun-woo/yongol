//ff:func feature=cli type=test control=sequence
//ff:what styleSet — app 폴더는 그 style.css를, 파일은 그 시트 하나를 읽는다
package cli

import (
	"path/filepath"
	"testing"
)

func TestStyleSet(t *testing.T) {
	dir := writeTree(t, map[string]string{
		"shop/style.css":           "@import \"tailwindcss\";\n",
		"shop/frontend/index.html": "<main></main>\n",
	})
	set, diags := styleSet(filepath.Join(dir, "shop"), true)
	if len(diags) != 0 || set.Shared == nil {
		t.Errorf("app folder: %v %+v", diags, set)
	}
	file := filepath.Join(dir, "shop", "style.css")
	set, diags = styleSet(file, false)
	if len(diags) != 0 || set.Shared == nil || set.Dir != filepath.Join(dir, "shop") {
		t.Errorf("file: %v %+v", diags, set)
	}
}

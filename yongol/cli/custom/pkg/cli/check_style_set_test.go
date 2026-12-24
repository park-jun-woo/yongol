//ff:func feature=cli type=test control=iteration dimension=1
//ff:what checkStyleSet — 바른 app 시트는 check 0(CLI 없으면 CSL-007 lint), 파싱 실패면 Check·Build 없이 그 진단만, 시트 파일 하나도 같다
package cli

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckStyleSet(t *testing.T) {
	sheet := "@import \"tailwindcss\";\n@theme {\n  --color-*: initial;\n  --color-white: #fff;\n  --color-black: #000;\n}\n"
	dir := writeTree(t, map[string]string{"shop/style.css": sheet, "bad/style.css": "@theme { --colour-x: red; }\n", "none/frontend/index.html": ""})
	for _, c := range []struct {
		path  string
		isDir bool
		ok    bool
		want  string
	}{
		{filepath.Join(dir, "shop"), true, true, "CSL-007"},
		{filepath.Join(dir, "shop", "style.css"), false, true, "CSL-007"},
		{filepath.Join(dir, "bad", "style.css"), false, false, "CSV-"},
		{filepath.Join(dir, "none"), true, false, "CSP-"},
	} {
		got := checkStyleSet(c.path, c.isDir, checkOptions{})
		if diagnostic.Generable(got) != c.ok || !strings.Contains(codesText(got), c.want) {
			t.Errorf("%s: %v", c.path, got)
		}
	}
}

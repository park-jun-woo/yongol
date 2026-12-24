//ff:func feature=orchestrator type=test control=sequence
//ff:what parseStyle 시험 — app 폴더에 style.css가 없으면 진단, 있으면 그 시트를 읽는다
package yongol

import (
	"path/filepath"
	"testing"
)

func TestParseStyle(t *testing.T) {
	dir := writeTree(t, accountFiles)
	if _, diags := parseStyle(filepath.Join(dir, "account")); len(diags) == 0 {
		t.Fatal("app without style.css: want a diagnostic")
	}
	dir = writeTree(t, map[string]string{"shop/style.css": "@import \"tailwindcss\";\n", "shop/frontend/home.html": "<main></main>\n"})
	if set, diags := parseStyle(filepath.Join(dir, "shop")); set == nil || len(diags) != 0 {
		t.Fatalf("app with style.css: %v %v", set, diags)
	}
}

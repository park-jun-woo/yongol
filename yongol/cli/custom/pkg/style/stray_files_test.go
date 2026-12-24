//ff:func feature=style type=test control=iteration dimension=1
//ff:what strayFiles — 폴더 하나의 DESIGN.md는 frontend 폴더일 때 lint, style.css는 읽는 시트가 아닐 때 check로 알리는가
package style

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

func TestStrayFiles(t *testing.T) {
	dir := rbWriteSpecs(t, map[string]string{
		"both/DESIGN.md":     "x",
		"both/style.css":     "x",
		"sheet/style.css":    "x",
		"dirs/DESIGN.md/":    "",
		"dirs/style.css/":    "",
		"empty/placeholder/": "",
	})
	read := map[string]bool{filepath.Join(dir, "sheet", FileName): true}
	cases := []struct {
		sub    string
		legacy bool
		want   []string
	}{
		{"both", true, []string{"CSL-001 lint parse both/DESIGN.md 0:0", "CSP-010 check parse both/style.css 0:0"}},
		{"both", false, []string{"CSP-010 check parse both/style.css 0:0"}},
		{"sheet", true, nil},
		{"dirs", true, nil},
		{"empty", true, nil},
		{"missing", true, nil},
	}
	for _, tc := range cases {
		diags := strayFiles(filepath.Join(dir, tc.sub), tc.legacy, read)
		if got := rbDiagStrings(diags, dir); !slices.Equal(got, tc.want) {
			t.Errorf("%s legacy=%v: %q, want %q", tc.sub, tc.legacy, got, tc.want)
		}
		if n := len(diags); n > 0 && !strings.Contains(diags[n-1].Advice, "specs/<app>/style.css") {
			t.Errorf("%s: advice %q", tc.sub, diags[n-1].Advice)
		}
	}
}

//ff:func feature=style type=test control=iteration dimension=1
//ff:what strays — 후보 위치(앱 폴더, frontend, Frontends)의 앱 시트 아닌 style.css(CSP-010)와 frontend 폴더들의 DESIGN.md(CSL-001)를 폴더 이름 순으로 알리는가
package style

import (
	"slices"
	"testing"
)

func TestStrays(t *testing.T) {
	dir := rbWriteSpecs(t, map[string]string{
		"style.css":                "x",
		"DESIGN.md":                "x",
		"frontend/DESIGN.md":       "x",
		"frontend/style.css":       "x",
		"frontend/admin/DESIGN.md": "x",
		"frontend/admin/style.css": "x",
		"web/DESIGN.md":            "x",
	})
	cases := []struct {
		name   string
		layout Layout
		want   []string
	}{
		{"default sheet", Layout{}, []string{"CSL-001 lint parse frontend/DESIGN.md 0:0", "CSP-010 check parse frontend/style.css 0:0"}},
		{"sheet in frontend", Layout{Shared: "./frontend/style.css"}, []string{"CSP-010 check parse style.css 0:0", "CSL-001 lint parse frontend/DESIGN.md 0:0"}},
		{"frontend directories in name order", Layout{Frontends: []string{"web", "frontend/admin"}}, []string{"CSL-001 lint parse frontend/DESIGN.md 0:0", "CSP-010 check parse frontend/style.css 0:0", "CSL-001 lint parse frontend/admin/DESIGN.md 0:0", "CSP-010 check parse frontend/admin/style.css 0:0", "CSL-001 lint parse web/DESIGN.md 0:0"}},
		{"root as a frontend directory", Layout{Frontends: []string{"."}}, []string{"CSL-001 lint parse DESIGN.md 0:0", "CSL-001 lint parse frontend/DESIGN.md 0:0", "CSP-010 check parse frontend/style.css 0:0"}},
	}
	for _, tc := range cases {
		if got := rbDiagStrings(strays(dir, tc.layout), dir); !slices.Equal(got, tc.want) {
			t.Errorf("%s: %q, want %q", tc.name, got, tc.want)
		}
	}
}

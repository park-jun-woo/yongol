//ff:func feature=style type=test control=iteration dimension=1
//ff:what ParseDir — 앱 폴더의 앱 시트만 읽고 CSP-001·CSP-010·CSL-001과 파싱 진단을 정렬해 돌려주는가
package style

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestParseDir(t *testing.T) {
	sheet := "@import \"tailwindcss\";\n@theme {\n  --color-a: #fff;\n}\n"
	bad := "@import \"tailwindcss\";\n@media print {}\n"
	frontends := Layout{Frontends: []string{"frontend/admin", "frontend/public"}}
	cases := []struct {
		name   string
		files  map[string]string
		layout Layout
		want   []string
		advice string
		shared string // File of Set.Shared relative to the app folder; "" = nil
	}{
		{"app sheet", map[string]string{"style.css": sheet, "frontend/public/": ""}, frontends, nil, "", "style.css"},
		{"legacy DESIGN.md in frontend", map[string]string{"style.css": sheet, "frontend/DESIGN.md": "# design"}, Layout{}, []string{"CSL-001 lint parse frontend/DESIGN.md 0:0"}, "", "style.css"},
		{"style.css in frontend", map[string]string{"style.css": sheet, "frontend/style.css": sheet}, Layout{}, []string{"CSP-010 check parse frontend/style.css 0:0"}, "specs/<app>/style.css", "style.css"},
		{"style.css in a frontend directory", map[string]string{"style.css": sheet, "frontend/admin/style.css": sheet}, frontends, []string{"CSP-010 check parse frontend/admin/style.css 0:0"}, "specs/<app>/style.css", "style.css"},
		{"sheet given elsewhere", map[string]string{"style.css": sheet, "web/site.css": sheet}, Layout{Shared: "web/site.css"}, []string{"CSP-010 check parse style.css 0:0"}, "specs/<app>/style.css", "web/site.css"},
		{"sheet given elsewhere missing", map[string]string{"style.css": sheet}, Layout{Shared: "web/site.css"}, []string{"CSP-010 check parse style.css 0:0", "CSP-001 check parse web/site.css 0:0"}, "every app folder has its own sheet", ""},
		{"DESIGN.md in a frontend directory", map[string]string{"style.css": sheet, "frontend/admin/DESIGN.md": "x"}, Layout{Frontends: []string{"frontend/admin/"}}, []string{"CSL-001 lint parse frontend/admin/DESIGN.md 0:0"}, "", "style.css"},
		{"parse diagnostics sorted by file", map[string]string{"style.css": bad, "frontend/DESIGN.md": "x"}, Layout{}, []string{"CSL-001 lint parse frontend/DESIGN.md 0:0", "CSP-003 check parse style.css 2:1"}, "", "style.css"},
		{"empty app folder", map[string]string{}, Layout{}, []string{"CSP-001 check parse style.css 0:0"}, "every app folder has its own sheet", ""},
		{"style.css is a directory", map[string]string{"style.css/": ""}, Layout{}, []string{"CSP-001 check parse style.css 0:0"}, "every app folder has its own sheet", ""},
	}
	for _, tc := range cases {
		dir := rbWriteSpecs(t, tc.files)
		set, diags := ParseDir(dir, tc.layout)
		if got := rbDiagStrings(diags, dir); !slices.Equal(got, tc.want) {
			t.Errorf("%s: diagnostics %q, want %q", tc.name, got, tc.want)
		}
		if tc.advice != "" && !slices.ContainsFunc(diags, func(d diagnostic.Diagnostic) bool { return strings.Contains(d.Advice, tc.advice) }) {
			t.Errorf("%s: no advice mentions %q: %v", tc.name, tc.advice, diags)
		}
		got := ""
		if set.Shared != nil {
			got, _ = filepath.Rel(dir, set.Shared.File)
		}
		if filepath.ToSlash(got) != tc.shared || set.Dir != dir {
			t.Errorf("%s: Dir %q Shared %q, want Dir %q Shared %q", tc.name, set.Dir, got, dir, tc.shared)
		}
	}
}

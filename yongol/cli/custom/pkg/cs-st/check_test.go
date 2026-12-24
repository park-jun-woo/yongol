//ff:func feature=csst type=test control=sequence
//ff:what Check — nil 세트·앱 시트 없음은 없음, nil 사이트는 건너뛰고, 맵의 사이트를 모두 모으며, 진단은 위치 순·validate·수준은 코드 글자대로
package csst

import (
	"strings"
	"testing"

	"github.com/park-jun-woo/stml"

	"github.com/park-jun-woo/yongol/pkg/style"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

const checkStyle = `@import "tailwindcss";
@layer components {
  .page { @apply px-4; }
  .btn-primary { @apply px-4 py-2; }
  .btn-danger { @apply px-4 py-2; }
}
`

func TestCheck(t *testing.T) {
	sheet := parseStyle(t, checkStyle)
	public := parseSite(t, "<main data-route=\"/\" class=\"page\">\n  <section class=\"page  lead\"></section>\n</main>\n")
	admin := parseSite(t, "<main data-route=\"/\"></main>\n<!-- layouts/shell.html -->\n<div class=\"btn-primary\"><slot data-outlet></slot></div>\n")
	if d := Check(nil, map[string]*stml.Site{"public": public}); d != nil {
		t.Fatalf("nil set: %v", d)
	}
	if d := Check(&style.Set{}, map[string]*stml.Site{"public": public}); d != nil {
		t.Fatalf("no app sheet: %v", d)
	}
	d := Check(&style.Set{Shared: sheet}, map[string]*stml.Site{"public": public, "admin": admin, "off": nil})
	if len(d) != 2 || d[0].Code != CodeCSSTV001 || !strings.HasSuffix(d[0].File, "page.html") || d[0].Line != 2 || d[0].Col != 25 || d[0].Phase != diagnostic.PhaseValidate || d[0].Level != diagnostic.LevelCheck {
		t.Fatalf("sites: %v", d)
	}
	if d[1].Code != CodeCSSTL001 || d[1].File != "style.css" || d[1].Line != 5 || d[1].Level != diagnostic.LevelLint {
		t.Fatalf("unused: %v", d[1])
	}
	if d := Check(&style.Set{Shared: sheet}, map[string]*stml.Site{"off": nil}); d != nil {
		t.Fatalf("no site: %v", d)
	}
}

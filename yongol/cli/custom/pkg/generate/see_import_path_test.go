//ff:func feature=generate type=test control=iteration dimension=1
//ff:what seeImportPath 시험 — TANGDOWN 패키지 디렉터리(같은 이름 Go 경로보다 먼저), internal/…, yongol/model·yongol/serve·yongol/async, tangstd/·tangdown/ 접두사, 그 밖의 논리 경로(모듈 아래), TANGDOWN 패키지가 아닌 상대 경로
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestSeeImportPath(t *testing.T) {
	doc := []*tangdown.Document{{}}
	groups := map[string][]*tangdown.Document{".": doc, "account": doc, "account/sub": doc, "log": doc}
	cases := []struct {
		pkg, dir, want string
		ok             bool
	}{
		{"..", "account", "m/internal/tangdown/shop/services", true},
		{"sub", "account", "m/internal/tangdown/shop/services/account/sub", true},
		{"./account", ".", "m/internal/tangdown/shop/services/account", true},
		{"log", ".", "m/internal/tangdown/shop/services/log", true},
		{"internal/account", "auth", "m/internal/account", true},
		{"yongol/model", "auth", "m/internal/model", true},
		{"yongol/serve", "auth", "m/internal/serve", true},
		{"yongol/async", "auth", "m/internal/async/shop", true},
		{"tangstd/errors", "auth", "", false},
		{"tangdown/log", "auth", "github.com/tangine/tangcore/go/pkg/log", true},
		{"pkg/pay", "auth", "m/pkg/pay", true},
		{"example.org/analysis/pkg/parse", "auth", "example.org/analysis/pkg/parse", true},
		{"..", ".", "", false},
		{"./nope", "auth", "", false},
	}
	for _, c := range cases {
		got, ok := seeImportPath(c.pkg, c.dir, "m", "shop", groups)
		if got != c.want || ok != c.ok {
			t.Errorf("seeImportPath(%q, %q) = %q, %v; want %q, %v", c.pkg, c.dir, got, ok, c.want, c.ok)
		}
	}
}

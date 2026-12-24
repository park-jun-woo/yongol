//ff:func feature=cli type=test control=sequence
//ff:what checkTangdownSet — 주어진 언어로 app 폴더 services를 파싱·검사하고, only가 있으면 그 파일 진단만 남긴다
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckTangdownSet(t *testing.T) {
	app := filepath.Join(tangdownAppSpecs(t, tangdownGozhip, "admin"), "admin")
	if got := checkTangdownSet(app, "ko", ""); !diagnostic.Generable(got) {
		t.Errorf("gozhip: %v", got)
	}
	dir := writeTree(t, map[string]string{"shop/services/posts.md": "# posts\n", "shop/services/users.md": "# users\n"})
	shop := filepath.Join(dir, "shop")
	if got := checkTangdownSet(shop, "ko", ""); len(got) != 2 {
		t.Errorf("all: %v", got)
	}
	only := filepath.Join(shop, "services", "posts.md")
	if got := checkTangdownSet(shop, "ko", only); len(got) != 1 || got[0].Code != tangdown.CodeNotTangdown {
		t.Errorf("only: %v", got)
	}
}

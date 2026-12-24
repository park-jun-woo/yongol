//ff:func feature=cli type=test control=sequence
//ff:what checkTangdownApp — 위 specs manifest의 언어로 app 폴더 services를 검사하고, manifest가 없으면 그 진단만(파싱 안 함)
package cli

import (
	"path/filepath"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func TestCheckTangdownApp(t *testing.T) {
	specs := tangdownAppSpecs(t, tangdownGozhip, "admin")
	if got := checkTangdownApp(filepath.Join(specs, "admin"), ""); !diagnostic.Generable(got) {
		t.Errorf("gozhip: %v", got)
	}
	lone := writeTree(t, map[string]string{"shop/services/x/Op.md": "not tangdown\n"})
	if got := checkTangdownApp(filepath.Join(lone, "shop"), ""); len(got) != 1 || got[0].Code != manifest.CodeRead {
		t.Errorf("no manifest: %v", got)
	}
}

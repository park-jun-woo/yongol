//ff:func feature=generate type=test control=sequence
//ff:what seeImports 시험 — 백엔드 Go import 경로로 바뀌는 별칭만 넣는다(tangstd/ 논리 경로 제외, 별칭은 TANGDOWN 이름 그대로)
package generate

import (
	"reflect"
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	tangast "github.com/tangine/tangcore/go/pkg/ast"
)

func TestSeeImports(t *testing.T) {
	sees := []tangast.See{{Alias: "모델", Package: "yongol/model"}, {Alias: "계정", Package: ".."}, {Alias: "error", Package: "tangstd/errors"}}
	got := seeImports(sees, "account", "m", "shop", map[string][]*tangdown.Document{".": {{}}})
	want := map[string]string{"모델": "m/internal/model", "계정": "m/internal/tangdown/shop/services"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
}

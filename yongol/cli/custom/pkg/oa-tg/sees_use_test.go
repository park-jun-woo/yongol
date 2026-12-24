//ff:func feature=oatg type=test control=iteration dimension=1
//ff:what seesUse — 자기 op 읽기, 같은 폴더·자원 문서의 규칙·op 없는 읽기는 보고, 다른 op의 do 인자·다른 폴더 읽기는 안 본다
package oatg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

func TestSeesUse(t *testing.T) {
	ops := testOps(t)
	e := endpoint{Op: &ops[1], Dir: "services/post"}
	other := &ops[0]
	cases := []struct {
		u    use
		want bool
	}{
		{use{Op: &ops[1], Kind: tangdown.KindFlow, Dir: "x", Site: siteArgument}, true},
		{use{Op: other, Kind: tangdown.KindFlow, Dir: "services/post", Site: "rule"}, true},
		{use{Op: other, Kind: tangdown.KindFlow, Dir: "services/post", Site: siteArgument}, false},
		{use{Kind: tangdown.KindFlow, Dir: "services/post", Site: siteArgument}, true},
		{use{Kind: tangdown.KindResource, Dir: "resources", Site: "requires"}, true},
		{use{Op: other, Kind: tangdown.KindFlow, Dir: "services/user", Site: "rule"}, false},
	}
	for _, c := range cases {
		if got := seesUse(e, c.u); got != c.want {
			t.Errorf("%+v: %v", c.u, got)
		}
	}
}

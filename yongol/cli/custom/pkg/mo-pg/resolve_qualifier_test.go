//ff:func feature=mopg type=test control=sequence
//ff:what resolveQualifier — 별칭으로, 별칭 없으면 이름으로, 별칭 있는 테이블의 이름은 아님
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestResolveQualifier(t *testing.T) {
	refs := []schema.TableRef{{Name: "users", Alias: "u"}, {Name: "posts"}}
	if r, ok := resolveQualifier(refs, "u"); !ok || r.Name != "users" {
		t.Errorf("alias: %+v %v", r, ok)
	}
	if r, ok := resolveQualifier(refs, "posts"); !ok || r.Name != "posts" {
		t.Errorf("name: %+v %v", r, ok)
	}
	if _, ok := resolveQualifier(refs, "users"); ok {
		t.Error("aliased name resolved")
	}
}

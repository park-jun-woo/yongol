//ff:func feature=postgres type=test control=sequence
//ff:what withFeature — 모든 쿼리에 feature 이름을 적고, 빈 목록은 그대로 둔다
package postgres

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestWithFeature(t *testing.T) {
	q := withFeature([]schema.Query{{Name: "A"}, {Name: "B", Feature: "old"}}, "post")
	if len(q) != 2 || q[0].Feature != "post" || q[1].Feature != "post" || q[1].Name != "B" {
		t.Errorf("queries = %+v", q)
	}
	if q := withFeature(nil, "post"); q != nil {
		t.Errorf("nil: %+v", q)
	}
}

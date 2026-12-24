//ff:func feature=mopg type=test control=sequence
//ff:what findTable — schema까지 맞는 테이블, 없으면 nil
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestFindTable(t *testing.T) {
	tables := []schema.Table{{Schema: "public", Name: "a"}, {Schema: "s", Name: "a", Archived: true}}
	if got := findTable(tables, schema.TableRef{Name: "a"}); got != &tables[0] {
		t.Errorf("public: %+v", got)
	}
	if got := findTable(tables, schema.TableRef{Schema: "s", Name: "a"}); got != &tables[1] {
		t.Errorf("schema: %+v", got)
	}
	if got := findTable(tables, schema.TableRef{Schema: "t", Name: "a"}); got != nil {
		t.Errorf("missing: %+v", got)
	}
}

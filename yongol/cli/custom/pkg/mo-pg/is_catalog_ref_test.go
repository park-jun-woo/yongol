//ff:func feature=mopg type=test control=iteration dimension=1
//ff:what isCatalogRef — pg_catalog·information_schema, 한정 없는 pg_* 만 카탈로그
package mopg

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

func TestIsCatalogRef(t *testing.T) {
	for _, r := range []schema.TableRef{{Schema: "pg_catalog", Name: "x"}, {Schema: "information_schema", Name: "tables"}, {Name: "pg_class"}} {
		if !isCatalogRef(r) {
			t.Errorf("catalog: %+v", r)
		}
	}
	for _, r := range []schema.TableRef{{Name: "posts"}, {Schema: "app", Name: "pg_x"}} {
		if isCatalogRef(r) {
			t.Errorf("table: %+v", r)
		}
	}
}

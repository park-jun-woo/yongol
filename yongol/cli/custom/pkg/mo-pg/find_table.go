//ff:func feature=mopg type=util control=iteration dimension=1
//ff:what findTable — 쿼리 테이블 참조가 가리키는 DDL 테이블(없으면 nil)
package mopg

import "github.com/park-jun-woo/yongol/pkg/schema"

// findTable returns the table of tables that r names, nil when none.
func findTable(tables []schema.Table, r schema.TableRef) *schema.Table {
	key := refKey(r)
	for i := range tables {
		if tableKey(tables[i]) == key {
			return &tables[i]
		}
	}
	return nil
}

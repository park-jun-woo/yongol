//ff:func feature=ftpg type=util control=iteration dimension=2
//ff:what refersTo — DDL 테이블들 중 하나라도 parent로 가는 FK(REFERENCES parent)를 가졌는가
package ftpg

import "github.com/park-jun-woo/yongol/pkg/schema"

// refersTo reports whether any of tables has a foreign key referencing
// table parent (any schema).
func refersTo(tables []schema.Table, parent string) bool {
	for _, t := range tables {
		for _, fk := range t.ForeignKeys {
			if fk.RefTable == parent {
				return true
			}
		}
	}
	return false
}

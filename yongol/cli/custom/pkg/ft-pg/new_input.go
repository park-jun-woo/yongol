//ff:func feature=ftpg type=util control=iteration dimension=2
//ff:what newInput — features 카탈로그와 DB별 DDL 테이블에서 규칙 입력(이름 → DDL 테이블들, DB 이름 순)을 만든다
package ftpg

import (
	"github.com/park-jun-woo/yongol/pkg/features"
	"github.com/park-jun-woo/yongol/pkg/schema"
)

// newInput indexes the DDL tables of every database of tables by table
// name, databases in name order.
func newInput(f *features.Document, tables map[string][]schema.Table) *input {
	in := &input{Features: f, Tables: map[string][]schema.Table{}}
	for _, db := range sortedKeys(tables) {
		for _, t := range tables[db] {
			in.Tables[t.Name] = append(in.Tables[t.Name], t)
		}
	}
	return in
}

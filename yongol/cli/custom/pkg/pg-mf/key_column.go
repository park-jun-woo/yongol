//ff:type feature=pgmf type=model
//ff:what keyColumn — API 키 테이블에 필요한 열 하나(이름, 사람이 읽는 꼴, 판정)
package pgmf

import "github.com/park-jun-woo/yongol/pkg/schema"

// keyColumn is one column the API key table must have. Form says what it
// must be; Fits judges a column of that name in its table.
type keyColumn struct {
	Name string
	Form string
	Fits func(schema.Table, schema.Column) bool
}

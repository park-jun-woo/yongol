//ff:func feature=postgres type=util control=sequence
//ff:what zeroRefColumn — 한 열 외래키가 가리키는 열(REFERENCES가 적은 열, 없으면 참조 테이블의 한 열 기본키, 정할 수 없으면 "")
package postgres

import "github.com/park-jun-woo/yongol/pkg/schema"

// zeroRefColumn returns the referenced column of the single-column
// foreign key fk into ref: the column REFERENCES names, else ref's
// primary key when it has one column, else "".
func zeroRefColumn(fk schema.ForeignKey, ref *schema.Table) string {
	if len(fk.RefColumns) == 1 {
		return fk.RefColumns[0]
	}
	if len(fk.RefColumns) == 0 && len(ref.PrimaryKey) == 1 {
		return ref.PrimaryKey[0]
	}
	return ""
}

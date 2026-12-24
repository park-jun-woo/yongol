//ff:type feature=postgres type=model
//ff:what elemKind — 주석 표시를 붙일 수 있는 요소의 종류
package postgres

// elemKind is the kind of source element an annotation can attach to.
type elemKind int

const (
	elemOther  elemKind = iota // statements and constraints that take no annotation
	elemTable                  // a CREATE TABLE statement
	elemColumn                 // a column definition
	elemInsert                 // a top-level INSERT statement
)

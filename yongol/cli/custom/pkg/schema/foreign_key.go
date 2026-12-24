//ff:type feature=schema type=model
//ff:what ForeignKey — 외래키(열, 참조 schema·테이블·열, ON DELETE/UPDATE)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// ForeignKey is one FOREIGN KEY / REFERENCES constraint.
type ForeignKey struct {
	Name       string   // constraint name; empty when unnamed
	Columns    []string // referencing columns of this table
	RefSchema  string   // the dialect's default schema when unqualified
	RefTable   string
	RefColumns []string       // empty when REFERENCES names no columns (= the referenced table's primary key)
	OnDelete   string         // FK* constant; FKNoAction when omitted
	OnUpdate   string         // FK* constant; FKNoAction when omitted
	Pos        diagnostic.Pos // the constraint's first token
}

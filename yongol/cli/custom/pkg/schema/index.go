//ff:type feature=schema type=model
//ff:what Index — UNIQUE 제약 또는 CREATE INDEX 하나
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Index is a UNIQUE constraint or a CREATE [UNIQUE] INDEX statement.
type Index struct {
	Name   string // empty for an unnamed UNIQUE constraint or an unnamed CREATE INDEX
	Unique bool
	Method string // access method in lower case; the dialect's default (PostgreSQL "btree") when not written
	Parts  []IndexPart
	Where  string // partial index predicate source text; empty if none
	Pos    diagnostic.Pos
}

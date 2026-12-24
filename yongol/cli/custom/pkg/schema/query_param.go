//ff:type feature=schema type=model
//ff:what QueryParam — 쿼리 매개변수 출현 하나($N, @x, sqlc.arg/narg/slice)
package schema

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// QueryParam is one parameter occurrence in a query.
type QueryParam struct {
	Style ParamStyle
	// Name is the sqlc name as written: the identifier of @x or
	// sqlc.arg(x) (case kept, dots of a qualified reference kept), or the
	// unquoted content of sqlc.arg('x') / sqlc.arg("x"). "" for $N.
	Name   string
	Quoted bool   // the name was a quoted string or identifier
	Number int    // N of $N; 0 for named parameters
	Text   string // the occurrence as written
	Pos    diagnostic.Pos
}

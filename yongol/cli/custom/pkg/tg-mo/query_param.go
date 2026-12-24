//ff:type feature=tgmo type=model
//ff:what queryParam — 쿼리의 이름 있는 매개변수 하나(이름, sqlc.narg 여부)
package tgmo

// queryParam is one named parameter of a query: its sqlc name and
// whether some occurrence is sqlc.narg (nullable: it may be left out).
type queryParam struct {
	Name     string
	Nullable bool
}

//ff:type feature=hurl type=model
//ff:what Filter — 쿼리 결과에 거는 필터(이름과 인자)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Filter transforms a query result. Name is the filter keyword (count,
// jsonpath, nth, regex, replace, split, toDate, ...); Args holds its
// arguments in source order.
type Filter struct {
	diagnostic.Pos
	Name string
	Args []Value
}

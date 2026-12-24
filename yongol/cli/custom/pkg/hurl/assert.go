//ff:type feature=hurl type=model
//ff:what Assert — [Asserts] 항목 하나(쿼리, 필터, 술어)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Assert is one [Asserts] line: "query filter* predicate". Pos is the start
// of the query.
type Assert struct {
	diagnostic.Pos
	Query     Query
	Filters   []Filter
	Predicate Predicate
}

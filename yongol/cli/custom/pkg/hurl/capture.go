//ff:type feature=hurl type=model
//ff:what Capture — [Captures] 항목 하나(변수 이름, 쿼리, 필터)
package hurl

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Capture is one [Captures] line: "name: query filter*". Pos is the start
// of the name.
type Capture struct {
	diagnostic.Pos
	Name    Template
	Query   Query
	Filters []Filter
}

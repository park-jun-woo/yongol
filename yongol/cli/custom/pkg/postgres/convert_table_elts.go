//ff:func feature=postgres type=parser control=iteration dimension=1
//ff:what convertTableElts — CREATE TABLE의 열·제약 목록을 테이블에 넣고 요소 구간을 돌려준다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// convertTableElts adds every column definition and table constraint of
// a CREATE TABLE to t and returns their source elements. stmtStart
// positions diagnostics for elements that carry no location.
func convertTableElts(f *sourceFile, t *schema.Table, elts []*pg.Node, stmtStart int) []element {
	var elems []element
	for _, n := range elts {
		if el, ok := convertTableElt(f, t, n, stmtStart); ok {
			elems = append(elems, el)
		}
	}
	return elems
}

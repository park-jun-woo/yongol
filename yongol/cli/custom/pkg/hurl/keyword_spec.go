//ff:type feature=hurl type=parser
//ff:what keywordSpec — 쿼리·필터 하나의 키워드와 인자 파서들
package hurl

// keywordSpec describes one query or filter: its keyword and the parsers
// of its arguments, each preceded by one or more spaces.
type keywordSpec struct {
	name string
	args []parseFn[Value]
}

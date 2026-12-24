//ff:func feature=postgres type=util control=iteration dimension=1
//ff:what sourceFile.lastTokenEnd — limit 앞 마지막 토큰(주석·; 제외)의 끝 오프셋
package postgres

import (
	"sort"

	pg "github.com/pganalyze/pg_query_go/v6"
)

// lastTokenEnd returns the end offset of the last token that ends at or
// before limit, skipping comments and ";" tokens; 0 when there is none.
func (f *sourceFile) lastTokenEnd(limit int) int {
	i := sort.Search(len(f.tokens), func(i int) bool { return int(f.tokens[i].End) > limit }) - 1
	for i >= 0 && (isComment(f.tokens[i]) || f.tokens[i].Token == pg.Token_ASCII_59) {
		i--
	}
	if i < 0 {
		return 0
	}
	return int(f.tokens[i].End)
}

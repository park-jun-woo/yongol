//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what numberedSQL — 쿼리 원문의 이름 있는 매개변수를 이름마다 $k로 바꾼 SQL과 k번째 이름(위치가 원문과 안 맞으면 거짓)
package tgmo

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// numberedSQL rewrites every named parameter occurrence of q (@x,
// sqlc.arg(x), sqlc.narg(x), sqlc.slice(x)) to $k, k numbering the
// distinct names in order of first occurrence, so pg_query can parse the
// statement; names[k-1] is the name of $k. The occurrences are found by
// their positions (q.SQL starts at q.Stmt.Pos); ok is false when one does
// not hold its text there.
func numberedSQL(q *schema.Query) (sql string, names []string, ok bool) {
	starts := []int{0}
	for i, r := range q.SQL {
		if r == '\n' {
			starts = append(starts, i+1)
		}
	}
	number := map[string]int{}
	var b strings.Builder
	last := 0
	for _, p := range q.Params {
		line := p.Pos.Line - q.Stmt.Pos.Line
		if p.Style == schema.ParamPositional || line < 0 || line >= len(starts) {
			return "", nil, false
		}
		at := starts[line] + p.Pos.Col - 1
		if line == 0 {
			at -= q.Stmt.Pos.Col - 1
		}
		if at < last || at > len(q.SQL) || !strings.HasPrefix(q.SQL[at:], p.Text) {
			return "", nil, false
		}
		if number[p.Name] == 0 {
			names = append(names, p.Name)
			number[p.Name] = len(names)
		}
		b.WriteString(q.SQL[last:at] + "$" + strconv.Itoa(number[p.Name]))
		last = at + len(p.Text)
	}
	b.WriteString(q.SQL[last:])
	return b.String(), names, true
}

//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditNumberedSQL — 쿼리 원문의 이름 있는 매개변수를 파싱된 위치에서 이름마다 $k로 바꾼 SQL과 k번째 이름($N·sqlc.slice가 있거나 위치가 원문과 안 맞으면 거짓)
package cli

import (
	"slices"
	"strconv"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// auditNumberedSQL rewrites every named parameter occurrence of q to $k so
// pg_query can parse the statement; names[k-1] is the name of $k. The
// occurrences are taken from their parsed positions (q.SQL starts at
// q.Stmt.Pos), never searched for. ok is false when one does not hold its
// text there, and for a query with a $N or sqlc.slice parameter.
func auditNumberedSQL(q *schema.Query) (sql string, names []string, ok bool) {
	names = auditParamNames(q)
	lines := strings.SplitAfter(q.SQL, "\n")
	var b strings.Builder
	last := 0
	for _, p := range q.Params {
		line := p.Pos.Line - q.Stmt.Pos.Line
		if p.Style == schema.ParamPositional || p.Style == schema.ParamSlice || line < 0 || line >= len(lines) {
			return "", nil, false
		}
		at := len(strings.Join(lines[:line], "")) + p.Pos.Col - 1
		if line == 0 {
			at -= q.Stmt.Pos.Col - 1
		}
		if at < last || at > len(q.SQL) || !strings.HasPrefix(q.SQL[at:], p.Text) {
			return "", nil, false
		}
		b.WriteString(q.SQL[last:at] + "$" + strconv.Itoa(slices.Index(names, p.Name)+1))
		last = at + len(p.Text)
	}
	return b.String() + q.SQL[last:], names, true
}

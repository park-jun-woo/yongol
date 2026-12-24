//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what mfaQueryProblem — yongol/mfa가 쓰는 쿼리가 없거나 종류·매개변수·결과의 꼴이 다르면 그 말(맞으면 빈 문자열)
package tgmo

import (
	"fmt"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// mfaQueryProblem says how q, the model query named want.Name (nil when
// there is none), differs from what yongol/mfa runs: absent, of another
// kind, with other named parameters, or with a result known not to be the
// boolean want asks for (an expression is not traced). It is "" when q
// fits. tables are the DDL tables of its database.
func mfaQueryProblem(want mfaQuery, q *schema.Query, tables []schema.Table) string {
	if q == nil {
		return "no database has it"
	}
	if q.Cmd != want.Cmd {
		return fmt.Sprintf("it is :%s", q.Cmd)
	}
	var have []string
	for _, p := range namedParams(q) {
		have = append(have, p.Name)
	}
	slices.Sort(have)
	if len(q.Params) == 0 || !slices.Equal(have, slices.Sorted(slices.Values(want.Params))) {
		return fmt.Sprintf("its named parameters are %v", have)
	}
	if kind := queryResultKind(q, tables, ""); want.Bool && kind != valueUnknown && kind != valueBool {
		return fmt.Sprintf("its result is no boolean (%s)", kind)
	}
	return ""
}

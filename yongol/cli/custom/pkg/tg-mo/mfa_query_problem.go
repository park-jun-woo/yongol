//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what mfaQueryProblem — yongol/mfa가 쓰는 쿼리가 없거나 종류·매개변수가 다르면 그 말(맞으면 빈 문자열)
package tgmo

import (
	"fmt"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/schema"
)

// mfaQueryProblem says how q, the model query named want.Name (nil when
// there is none), differs from what yongol/mfa runs: absent, of another
// kind, or with other named parameters. It is "" when q fits.
func mfaQueryProblem(want mfaQuery, q *schema.Query) string {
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
	return ""
}

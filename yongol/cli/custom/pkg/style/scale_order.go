//ff:func feature=style type=rule control=iteration dimension=1
//ff:what scaleOrder — 크기 순위가 더 큰 토큰의 값이 앞 토큰보다 크지 않으면 알린다(같은 순위는 건너뜀)
package style

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// scaleOrder reports every size token whose value is not larger than the
// one of the next smaller size name. Values in units other than px and rem
// cannot be compared and are left out.
func scaleOrder(tokens []Token) []finding {
	var out []finding
	sized := sizedTokens(tokens)
	for i := 1; i < len(sized); i++ {
		prev, t := sized[i-1], sized[i]
		check := policy.CheckingCSL002
		if t.Namespace == "breakpoint" || t.Namespace == "container" {
			check = policy.CheckingCSV006
		}
		if judge(check, map[string]any{
			"pixels":    t.px,
			"previous":  prev.px,
			"rank":      t.rank,
			"priorRank": prev.rank,
		}) {
			out = append(out, finding{Pos: t.Pos, Message: t.Name + " (" + t.Value + ") is not larger than " + prev.Name + " (" + prev.Value + ")", Advice: "give larger size names larger values: " + strconv.Quote(prev.Key) + " < " + strconv.Quote(t.Key)})
		}
	}
	return out
}

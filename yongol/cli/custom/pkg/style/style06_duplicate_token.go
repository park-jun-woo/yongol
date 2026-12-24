//ff:func feature=style type=rule control=iteration dimension=2
//ff:what CSV-004 — 같은 시트에서 같은 토큰을 두 번 선언했는가
package style

import (
	"strconv"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// style06DuplicateToken: a token is declared once per sheet. CSS would keep
// the last value silently.
func style06DuplicateToken(set *Set) []finding {
	var out []finding
	for _, s := range sheets(set) {
		first := map[string]int{}
		for _, t := range s.Tokens {
			if line, ok := first[t.Name]; judge(policy.CheckingCSV004, map[string]any{"declared": ok}) {
				out = append(out, finding{Pos: t.Pos, Message: t.Name + " is already declared on line " + strconv.Itoa(line), Advice: "keep one declaration"})
				continue
			}
			first[t.Name] = t.Pos.Line
		}
	}
	return out
}

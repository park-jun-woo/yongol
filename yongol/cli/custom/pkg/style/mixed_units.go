//ff:func feature=style type=rule control=iteration dimension=1
//ff:what mixedUnits — 첫 토큰과 단위가 다른 토큰마다 알린다(값이 길이가 아닌 것은 CSV-003 몫)
package style

import policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"

// mixedUnits reports every token whose unit differs from the first
// token's. Values that are not lengths are CSV-003's and skipped.
func mixedUnits(tokens []Token) []finding {
	var out []finding
	first, firstUnit := "", ""
	for _, t := range tokens {
		_, unit, ok := lengthUnit(t.Value)
		switch {
		case !ok || unit == "": // 0 compares with any unit
		case first == "":
			first, firstUnit = t.Name, unit
		case judge(policy.CheckingCSV005, map[string]any{"unit": unit, "first": firstUnit}):
			out = append(out, finding{Pos: t.Pos, Message: t.Name + " is in " + unitName(unit) + " but " + first + " is in " + unitName(firstUnit), Advice: "write every value of this namespace in one unit (rem)"})
		}
	}
	return out
}

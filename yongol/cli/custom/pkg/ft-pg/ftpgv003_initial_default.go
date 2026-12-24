//ff:func feature=ftpg type=rule control=iteration dimension=2
//ff:what FTPGV-003 — features 시작 상태(첫 상태)가 DDL 상태 열의 DEFAULT 문자열이 아님(위치: 첫 상태 키)
package ftpg

import "fmt"

// ftpgv003InitialDefault finds features tables with states whose DDL
// table's state column (stateDefaultViolation) has no DEFAULT, or a DEFAULT other
// than the string literal of the first state. Tables whose state column
// cannot be told are not judged.
func ftpgv003InitialDefault(in *input) []finding {
	var out []finding
	for _, k := range sortedKeys(in.Features.Tables) {
		states := in.Features.Tables[k].States
		if len(states) == 0 {
			continue
		}
		for _, t := range in.Tables[k] {
			c, ok := stateDefaultViolation(t, states)
			if !ok {
				continue
			}
			init := states[0].Name
			out = append(out, finding{Pos: featuresPos(in.Features, "tables."+k+".states."+init), Message: fmt.Sprintf("initial state %q of features table %q (its first state) is not the DEFAULT of its state column %s.%s (%s)", init, k, t.Name, c.Name, defaultText(c)), Advice: fmt.Sprintf("Give %s.%s DEFAULT '%s', or write the state new rows start in first under states", t.Name, c.Name, init)})
		}
	}
	return out
}

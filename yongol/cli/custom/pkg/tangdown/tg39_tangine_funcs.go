//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-034 — tangstd/<pkg> 참조가 tangstd에 없는 패키지이거나, 부르는 함수가 그 Funcs에 없거나 종류·in/out 이름이 맞지 않는다(문서 하나)
package tangdown

import (
	"fmt"
	"strings"
)

// tangstdPrefix is the built-in logical path prefix of the tangstd
// packages (tangstd/<pkg>).
const tangstdPrefix = "tangstd/"

// tg39TangineFuncs checks references to tangdown/check and tangstd/<pkg>
// against the hosts linked into yongol (tangineFuncs), in See order:
// the package exists, and each call is in its Funcs registry with a
// matching kind and in/out names (funcFindings). User code packages
// (internal/<path>) are checked across SSOTs by CheckFuncs.
func tg39TangineFuncs(d *Document) []finding {
	var out []finding
	done := map[string]bool{}
	for _, see := range d.AST.Sees {
		funcs, ok := tangineFuncs[see.Package]
		switch {
		case done[see.Package], !ok && !strings.HasPrefix(see.Package, tangstdPrefix):
		case !ok:
			out = append(out, finding{At: orLine(see.PackageSpan, see.Line), Message: fmt.Sprintf("tangstd package %s of %q does not exist in the tangstd yongol generates with", see.Package, see.Alias), Advice: "Fix the package name after tangstd/"})
		default:
			done[see.Package] = true
			out = append(out, d.funcFindings(see.Package, funcs)...)
		}
	}
	return out
}

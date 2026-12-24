//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what CheckFuncs — 사용자 코드(internal/<경로>)와 yongol/serve host 참조를 그 패키지 Funcs 레지스트리와 교차 검사(R2) YGV-034, 결과를 버리는 do(YGL-005). 읽지 못한 패키지(unread)의 참조는 보지 않는다
package tangdown

import (
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckFuncs checks every reference of s to a user code package
// internal/<path> against pkgs, the packages under specs/internal (R2,
// YGV-034): the package exists and the function is in its Funcs
// registry with a matching kind and in/out names (funcFindings). A do
// of a function whose Usage has out: names must write an output
// (droppedOutputFindings, YGL-005 lint). A reference to yongol/serve,
// yongol/async, yongol/apikey, yongol/oidc or yongol/mfa is checked the same way: pkgs
// holds it when the project, or the app of s, has it. References to the packages of unread are left
// alone: the document that says what they hold has diagnostics of its own.
func CheckFuncs(s *Set, pkgs []custom.Package, unread ...string) []diagnostic.Diagnostic {
	byPath := map[string][]custom.Func{}
	for _, p := range pkgs {
		byPath[p.Path] = p.Funcs
	}
	var out []diagnostic.Diagnostic
	for _, d := range s.Docs {
		if d.AST == nil {
			continue
		}
		var found, dropped []finding
		done := map[string]bool{}
		for _, see := range d.AST.Sees {
			funcs, ok := byPath[see.Package]
			switch {
			case slices.Contains(unread, see.Package):
			case pathClass(see.Package) != classUser && see.Package != PathServe && see.Package != PathAsync && see.Package != PathAPIKey && see.Package != PathOIDC && see.Package != PathMFA && d.Imports[see.Alias] == "":
			case judge(policy.CheckingYGV034, map[string]any{"packageFound": ok}):
				found = append(found, missingPackage(see))
			case done[see.Package]:
			default:
				done[see.Package] = true
				found = append(found, d.funcFindings(see.Package, funcs)...)
				dropped = append(dropped, d.droppedOutputFindings(see.Package, funcs)...)
			}
		}
		for _, f := range found {
			pos, end := d.at(f.At)
			out = append(out, diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelCheck, Code: CodeFuncs, Message: f.Message, Advice: f.Advice})
		}
		for _, f := range dropped {
			pos, end := d.at(f.At)
			out = append(out, diagnostic.Diagnostic{Pos: pos, End: end, Phase: diagnostic.PhaseValidate, Level: diagnostic.LevelLint, Code: CodeDroppedOutput, Message: f.Message, Advice: f.Advice})
		}
	}
	diagnostic.Sort(out)
	return out
}

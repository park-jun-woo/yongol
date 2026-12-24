//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what YGV-029 — 맥락 경로의 루트가 그 문서의 어휘(current-claim, request, query, client, message, 행 키, do 출력 키)에 없다
package tangdown

import "fmt"

// tg34ContextRoot finds context paths whose root is outside the
// document's vocabulary (GRAMMAR.md): such a path cannot be checked
// against any SSOT and would read nothing at run time. In a document with
// an endpoint the do arguments are left to tangdown's TGV-041 (the package
// check told the host keys, hostContextKeys): it reports, at the same
// argument, every root this rule would — no host key, no do output of the
// body — and also a read before the step that writes it (a root only a
// `required` line names is still reported here, at that line).
func tg34ContextRoot(d *Document) []finding {
	roots := d.contextRoots()
	var out []finding
	for _, r := range d.references() {
		if r.Site == "argument" && len(d.AST.Provides) > 0 {
			continue
		}
		if !d.knownRoot(r.Steps[0], roots) {
			out = append(out, finding{At: posSpan(r.Pos), Message: fmt.Sprintf("context root %q (in %s of %q) is not current-claim, request, query, client, message, a row key or a do output key", r.Steps[0], r.Site, r.Owner), Advice: "Write the value to the context with a do output first (해서 {…: 맥락[\"key\"]} 에 쓴다) or read it through a reserved root"})
		}
	}
	return out
}

//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what defeatersOf — 꺾인 반박을 꺾은 것들: 성립한 면제, 면제 목록 사유, 가림(supersedes)
package manifest

import "github.com/tangine/tangine/go/pkg/tangine"

// defeatersOf lists what defeated or excluded rebuttal e of rule r.
func defeatersOf(r rule, e tangine.TraceEntry, trace []tangine.TraceEntry) []string {
	var by []string
	for _, x := range r.Except {
		if c, ok := traceNode(trace, kindCond, string(x)); ok && c.Activated {
			by = append(by, "except "+string(x))
		}
	}
	if w, ok := traceNode(trace, kindWaiver, string(r.ID)); ok && w.Activated {
		reason, _ := w.Evidence.(string)
		by = append(by, "waiver: "+reason)
	}
	if e.Excluded {
		by = append(by, "superseded")
	}
	return by
}

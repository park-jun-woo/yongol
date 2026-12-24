//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what CheckOps — features op·handle과 op·처리기 문서(업무) 교차 검사(YGV-033)와 업무 종류별 맥락·응답·발행 검사(YGV-036~039), 상태 간선 검사(YGV-042), 쓰지 않는 전이(YGL-004)·그 밖의 자원 사안(YGL-006)
package tangdown

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckOps matches the ops and topic handles of the features catalog f
// with the documents of s by name (YGV-033): every op and handle has a
// document whose endpoint is named after it, anywhere under services/, and extra endpoints may be local workflows. A missing document
// is reported at the entry in the catalog, the others at the endpoint.
// Cases-only documents have no endpoint and are not matched. Each matched
// document is then checked as what the catalog says it is (entryDiags:
// YGV-036..039). The transition cases of the resource documents are
// matched with the features states (YGV-042) and every transition must
// be judged by some document (YGL-004), as every other resource case
// (YGL-006). A nil
// catalog checks nothing.
func CheckOps(s *Set, f *features.Document) []diagnostic.Diagnostic {
	if f == nil {
		return nil
	}
	eps := s.endpoints()
	cases := s.caseIndex()

	var out []diagnostic.Diagnostic
	entries := catalogEntries(f)
	names := map[string]bool{}
	for _, e := range entries {
		names[e.Name] = true
	}
	for name := range eps {
		if !names[name] {
			entries = append(entries, catalogEntry{Name: name})
		}
	}
	for _, e := range entries {
		refs := eps[e.Name]
		switch {
		case judge(policy.CheckingYGV033, map[string]any{"site": "endpoint", "entry": e.What, "endpoints": len(refs)}):
			out = append(out, opsDiag(featuresPos(f, e.Key), fmt.Sprintf("%s %q of feature %q has no document (services/**/%s.md with endpoint %q)", e.What, e.Name, e.Feature, e.Name, e.Name)))
		case len(refs) > 0 && (e.Op != nil || e.Topic != nil):
			ep := refs[0]
			out = append(out, ep.Doc.entryDiags(e)...)
			out = append(out, ep.Doc.diagnosticDiags(f, e, cases)...)
		}
	}
	out = append(out, s.stateEdgeDiags(f)...)
	out = append(out, s.unusedTransitionDiags()...)
	out = append(out, s.unusedCaseDiags()...)
	diagnostic.Sort(out)
	return out
}

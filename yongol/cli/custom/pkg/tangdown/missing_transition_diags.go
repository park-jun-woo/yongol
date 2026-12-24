//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-042 — features 상태 간선(A → B)에 자원 문서의 전이 사안이 없다
package tangdown

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// missingTransitionDiags reports every edge of the features states of
// table key (a next state other than the state itself) that has no
// transition case: have holds table + "\x00" + case name of every
// transition of the resource documents. The diagnostic is at the state in
// the catalog.
func missingTransitionDiags(f *features.Document, key string, have map[string]bool) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, st := range f.Tables[key].States {
		for _, n := range st.Next {
			if !judge(policy.CheckingYGV042, map[string]any{
				"counterpart": have[key+"\x00"+st.Name+arrow+n],
				"from":        st.Name,
				"to":          n,
			}) {
				continue
			}
			msg := fmt.Sprintf("features edge %q of table %q has no transition case in services/%s.md", st.Name+arrow+n, key, key)
			out = append(out, validateDiag(featuresPos(f, "tables."+key+".states."+st.Name), CodeStateEdges, msg, "Write the case `"+st.Name+arrow+n+"` 의 경우에 whose general rule tests the current state "+st.Name+", or remove the edge"))
		}
	}
	return out
}

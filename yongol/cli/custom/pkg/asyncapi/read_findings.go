//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what readFindings — ws op의 문서가 읽는 request 키가 메시지 속성인지, 메시지에 없는 query를 읽지 않는지(AATGV-002)
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readFindings checks refs, the context reads of the receive operations
// ops (requestReads).
func readFindings(ops map[string]*Operation, refs []tangdown.Reference, catalogs map[string]bool) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, r := range refs {
		o := ops[r.Doc]
		if o == nil {
			continue
		}
		if r.Steps[0] == "query" {
			out = append(out, crossIssue(r.Pos, CodeRequest, r.Doc, fmt.Sprintf("the document of %s reads query, but a message has none", r.Doc), "Read the message property through request"))
			continue
		}
		if r.Steps[0] != "request" || len(r.Steps) < 2 || r.Steps[1] == "catalog" && catalogs[r.Doc] {
			continue
		}
		if keyed(o.Message().Payload, r.Steps[1]) == nil {
			out = append(out, crossIssue(r.Pos, CodeRequest, r.Doc, fmt.Sprintf("message %s of %s does not supply request[%q]", o.Message().Key, r.Doc, r.Steps[1]), "Add the property to the message payload, or fix the key (kebab-case of the property name)"))
		}
	}
	return out
}

//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what sendFindings — yongol/async do의 인자를 그 이름의 send 메시지와 대조(AATGV-004). 모르는 이름은 YGV-034가 알린다
package asyncapi

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// sendFindings checks the arguments of every yongol/async statement whose
// function is a send operation of doc.
func sendFindings(doc *Document, execs []tangdown.OpExec) []diagnostic.Diagnostic {
	sends := map[string]*Operation{}
	for _, o := range doc.Sends() {
		sends[o.Key] = o
	}
	var out []diagnostic.Diagnostic
	for _, e := range execs {
		o := sends[e.Exec.Func.Name]
		if o == nil {
			continue
		}
		if doc.IsServer() { // a client has one connection, and its own code writes to it
			out = append(out, sendArgument(o, e, "to")...)
		}
		out = append(out, sendArgument(o, e, "payload")...)
	}
	return out
}

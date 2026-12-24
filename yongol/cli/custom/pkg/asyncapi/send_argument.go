//ff:func feature=asyncapi type=rule control=selection
//ff:what sendArgument — 보내기 do의 인자 하나(to 또는 payload)가 있는지, 그 자리에 적은 payload가 메시지와 맞는지
package asyncapi

import (
	"fmt"
	"slices"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// sendArgument checks the argument name of the statement e, which sends
// the message of o. A payload that is a context reference is checked when
// it is sent.
func sendArgument(o *Operation, e tangdown.OpExec, name string) []diagnostic.Diagnostic {
	pos, _ := e.At(e.Exec.Func.Span)
	i := slices.IndexFunc(e.Exec.Args, func(a ast.DoArg) bool { return a.Name == name })
	switch {
	case i < 0 && name == "payload":
		return []diagnostic.Diagnostic{crossIssue(pos, CodeSend, o.Key, fmt.Sprintf("%s is sent without payload", o.Key), "Write payload: {…}")}
	case i < 0:
		return []diagnostic.Diagnostic{crossIssue(pos, CodeSend, o.Key, fmt.Sprintf("%s is sent without %s", o.Key, name), "Write {to: <connection id>, payload: {…}}")}
	case name != "payload" || e.Exec.Args[i].Kind == ast.CtxArg:
		return nil
	case e.Exec.Args[i].Kind != ast.ObjectArg:
		return []diagnostic.Diagnostic{crossIssue(pos, CodeSend, o.Key, fmt.Sprintf("the payload of %s is not an object", o.Key), "Write {<property>: …}")}
	}
	return payloadFindings(o.Message(), e, e.Exec.Args[i].Items, CodeSend, o.Key)
}

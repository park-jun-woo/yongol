//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what answerFindings — receive 오퍼레이션의 reply와 업무가 만드는 응답을 대조(AATGV-003)
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// answerFindings compares the reply of o with the response statements the
// endpoint of o reaches (execs). response.JSON makes the reply; the other
// functions of the package say things a message has no place for.
func answerFindings(o *Operation, execs []tangdown.OpExec) []diagnostic.Diagnostic {
	reply := o.ReplyMessage()
	answered := false
	var out []diagnostic.Diagnostic
	for _, e := range execs {
		if e.Package != pathResponse {
			continue
		}
		pos, _ := e.At(e.Exec.Func.Span)
		switch {
		case e.Exec.Func.Name != "JSON":
			out = append(out, crossIssue(pos, CodeAnswer, o.Key, fmt.Sprintf("%s answers a message with response.%s, which a message has no place for", o.Key, e.Exec.Func.Name), "Answer with response.JSON: its arguments are the properties of the reply"))
		case reply == nil:
			out = append(out, crossIssue(pos, CodeAnswer, o.Key, fmt.Sprintf("%s makes a response, but its receive operation has no reply", o.Key), "Declare reply on the operation, or drop the response"))
		default:
			answered = true
			out = append(out, payloadFindings(reply, e, e.Exec.Args, CodeAnswer, o.Key)...)
		}
	}
	if reply != nil && !answered {
		out = append(out, crossIssue(o.Reply.Pos, CodeAnswer, o.Key, fmt.Sprintf("receive operation %s has a reply, but its endpoint makes no response", o.Key), "Answer with response.JSON in the endpoint, or drop reply"))
	}
	return out
}

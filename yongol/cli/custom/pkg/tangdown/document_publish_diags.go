//ff:func feature=tangdown type=rule control=iteration dimension=1
//ff:what Document.publishDiags — op 문서의 큐 발행을 op의 publish 명세와 대조(YGV-039: 명세 밖 발행, 키 불일치, 명세에 있는데 발행 안 함)
package tangdown

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/features"
	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// publishDiags checks the queue Publish do statements of the operation
// document d against the publish list of op: each publishes a listed
// topic with the message fields as payload keys (publishProblem), and
// every listed topic is published; a topic never published is reported at
// the endpoint.
func (d *Document) publishDiags(op features.Op) []diagnostic.Diagnostic {
	specs := map[string]map[string]bool{}
	for _, p := range op.Publish {
		specs[p.Topic] = messageKeys(p.Message)
	}
	done := map[string]bool{}
	var out []diagnostic.Diagnostic
	for _, e := range d.execs() {
		if !d.isHost(e, pathQueue, "Publish") {
			continue
		}
		topic, problem := publishProblem(e, specs)
		done[topic] = true
		if problem != "" {
			out = append(out, d.crossDiag(CodePublishSpec, stmtSpan(e.Line, e.Col, e.EndLine, e.EndCol), problem, "Publish exactly the topics the op lists under publish in features.yaml, each with a payload of its message fields"))
		}
	}
	for _, p := range op.Publish {
		if judge(policy.CheckingYGV039, map[string]any{"published": done[p.Topic]}) {
			out = append(out, d.crossDiag(CodePublishSpec, d.endpointSpan(), fmt.Sprintf("op %q lists publish %q in features, but its endpoint never publishes it", op.OperationID, p.Topic), "Publish it with {topic: \""+p.Topic+"\", payload: {…}} 로 `큐`.`Publish` 한다, or drop it from the op's publish"))
		}
	}
	return out
}

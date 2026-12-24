//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkRequestCorrelation — receive 오퍼레이션 하나의 요청·답·거절 메시지 correlationId 짝(AAV-013)
package asyncapi

import (
	"fmt"

	policy "github.com/park-jun-woo/yongol/pkg/asyncapi/internal/asyncapi"
	"github.com/tangine/tangine/go/pkg/tangine"
)

func (r *reader) checkRequestCorrelation(ch *Channel, op *Operation) {
	request, reply := op.Message(), op.ReplyMessage()
	if request.CorrelationID == nil {
		if reply != nil && reply.CorrelationID != nil {
			r.report(CodeCorrelation, reply.CorrelationID.node, fmt.Sprintf("operation %s: reply message %q has a correlationId but message %q has none", op.Key, reply.Key, request.Key), "Give both a correlationId or neither")
		}
		return
	}
	ctx := tangine.NewContext()
	ctx.Set("reply", correlationState(reply))
	ctx.Set("rejection", correlationState(ch.ErrorMessage))
	ctx.Set("different-type", differentType(request, reply) || differentType(request, ch.ErrorMessage))
	ctx.Set("optional-request", demands(reply) && !demands(request))
	if score, _ := policy.CheckingAAV013(ctx, nil); score <= 0 {
		return
	}
	r.report(CodeCorrelation, request.CorrelationID.node, fmt.Sprintf("operation %s: the correlationId of message %q cannot be copied into its answer", op.Key, request.Key), "Give the reply message (or, without a reply, the refusal message) a correlationId of the same type, and require it in the request when the reply requires it")
}

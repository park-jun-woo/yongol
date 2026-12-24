//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkCorrelations — 채널의 correlationId가 저마다 짝을 갖는지(AAV-013). 요청 쪽은 사안 AAV013으로 판정한다
package asyncapi

import "fmt"

func (r *reader) checkCorrelations(ch *Channel) {
	carried := false
	for _, op := range r.doc.operations("send") {
		if c := op.Message().CorrelationID; op.Channel == ch && c != nil {
			r.report(CodeCorrelation, c.node, fmt.Sprintf("operation %s sends message %q first, so its correlationId pairs with nothing", op.Key, op.Message().Key), "Drop the correlationId; the payload property itself stays usable")
		}
	}
	for _, f := range ch.Frames {
		carried = carried || f.Message.CorrelationID != nil
		r.checkRequestCorrelation(ch, f.Operation)
	}
	if e := ch.ErrorMessage; e != nil && e.CorrelationID != nil && !carried {
		r.report(CodeCorrelation, e.CorrelationID.node, fmt.Sprintf("the refusal message %q has a correlationId but no receive message of channel %q has one", e.Key, ch.Key), "")
	}
}

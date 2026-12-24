//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what asyncChannelFor — 채널 하나의 생성 값: receive 오퍼레이션마다 서명, sends 가운데 이 채널의 이름, x-yongol-error의 거절 메시지
package generate

import "github.com/park-jun-woo/yongol/pkg/asyncapi"

// asyncChannelFor describes ch; sends are the send operations of its
// document. In the refusal message every const
// property is written, required or not: nobody else could fill it.
func asyncChannelFor(ch *asyncapi.Channel, sends []*asyncapi.Operation) asyncChannelData {
	d := asyncChannelData{Address: ch.Address}
	for _, f := range ch.Frames {
		d.Operations = append(d.Operations, asyncOperationFor(f.Operation, f.Signature))
	}
	for _, op := range sends {
		if op.Channel == ch {
			d.Sends = append(d.Sends, op.Key)
		}
	}
	if m := ch.ErrorMessage; m != nil {
		refusal := asyncMessageFor(m, m.Payload.Properties)
		d.Error = &refusal
	}
	return d
}

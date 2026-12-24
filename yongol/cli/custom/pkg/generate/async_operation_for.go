//ff:func feature=generate type=generator control=sequence
//ff:what asyncOperationFor — 오퍼레이션 하나의 생성 값. receive면 서명과 답까지
package generate

import "github.com/park-jun-woo/yongol/pkg/asyncapi"

// asyncOperationFor describes op, an operation of a server document;
// signature is that of its frame.
func asyncOperationFor(op *asyncapi.Operation, signature []asyncapi.Property) asyncOperationData {
	m := op.Message()
	d := asyncOperationData{Name: op.Key, Message: asyncMessageFor(m, asyncRequired(m.Payload.Properties)), Signature: asyncConsts(signature)}
	if r := op.ReplyMessage(); r != nil {
		reply := asyncMessageFor(r, asyncRequired(r.Payload.Properties))
		d.Reply = &reply
	}
	return d
}

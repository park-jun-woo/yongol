//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readChannelMessage — 채널 메시지 하나를 #/components/messages/<이름> 또는 그 자리의 정의에서 읽는다
package asyncapi

import "fmt"

func (r *reader) readChannelMessage(ch *Channel, e entry) {
	ref := find(e.val, "$ref").val
	if ref == nil {
		m := r.readMessage(e)
		r.inline = append(r.inline, m)
		ch.Messages = append(ch.Messages, m)
		return
	}
	r.onlyRef(e.val)
	m := &Message{Key: e.key.Value, Pos: r.pos(e.key)}
	ch.Messages = append(ch.Messages, m)
	name, ok := refUnder(e.val, "components", "messages")
	if !ok || find(find(find(r.root, "components").val, "messages").val, name).val == nil {
		r.report(CodeRef, ref, fmt.Sprintf("message $ref %q must point to #/components/messages/<name> of this document", text(ref)), "")
		return
	}
	if def := r.messages[name]; def != nil {
		m.Payload, m.CorrelationID = def.Payload, def.CorrelationID
	}
}

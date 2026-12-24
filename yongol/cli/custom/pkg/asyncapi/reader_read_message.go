//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readMessage — 메시지 정의 하나: 부분집합 키, 내용 형식, payload 스키마의 꼴, correlationId
package asyncapi

import "fmt"

func (r *reader) readMessage(e entry) *Message {
	r.checkFields(e.val, "message")
	r.checkContentType(find(e.val, "contentType").val)
	m := &Message{Key: e.key.Value, Pos: r.pos(e.key)}
	m.CorrelationID = r.readCorrelationID(find(e.val, "correlationId").val)
	payload := find(e.val, "payload")
	if payload.val == nil {
		r.report(CodePayload, e.key, fmt.Sprintf("message %q has no payload", m.Key), "Give the message a payload schema of type: object")
		return m
	}
	r.checkSchema(payload.val)
	m.Payload = &Payload{Pos: r.pos(payload.key), node: payload.val}
	return m
}

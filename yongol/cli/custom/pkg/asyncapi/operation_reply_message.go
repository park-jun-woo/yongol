//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Operation.ReplyMessage — 답 메시지. 답이 없으면 nil
package asyncapi

// ReplyMessage returns the message the operation answers with, nil when it
// has no reply.
func (op *Operation) ReplyMessage() *Message {
	if op.Reply == nil || len(op.Reply.Messages) == 0 {
		return nil
	}
	return op.Reply.Messages[0]
}

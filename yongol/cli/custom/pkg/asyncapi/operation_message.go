//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Operation.Message — 오퍼레이션의 첫 메시지(서버 문서에서는 하나뿐인 메시지)
package asyncapi

// Message returns the operation's message: the only one in a server
// document, the first one otherwise, nil when it has none.
func (op *Operation) Message() *Message {
	if len(op.Messages) == 0 {
		return nil
	}
	return op.Messages[0]
}

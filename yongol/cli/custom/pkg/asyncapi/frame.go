//ff:type feature=asyncapi type=model
//ff:what Frame — receive 오퍼레이션 하나와 그 메시지를 다른 receive 메시지에서 가르는 const 속성들
package asyncapi

// Frame tells how to recognise the message of one receive operation. An
// incoming object belongs to it when every property of Signature is present
// with its Const value. No object can match two frames of a channel. The
// signature is empty when the channel has a single receive operation.
type Frame struct {
	Operation *Operation
	Message   *Message
	Signature []Property // in the order of the payload's properties
}

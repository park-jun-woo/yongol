//ff:type feature=asyncapi type=model
//ff:what Reply — receive 오퍼레이션의 답(채널과 메시지)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Reply is the reply of an operation. In a server document Channel is the
// operation's own channel and Messages holds exactly one message. In a
// client document what the file leaves out, or writes as a $ref, stays nil.
type Reply struct {
	Channel  *Channel
	Messages []*Message
	Pos      diagnostic.Pos // the reply key
}

//ff:type feature=asyncapi type=model
//ff:what Operation — operations의 항목 하나(이름, action, 채널, 메시지, 답)
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// Operation is one entry of operations. Action is from the app's point of
// view: "receive" is what the app takes in, "send" what it puts out. In a
// server document it has exactly one message; Message and ReplyMessage read
// it. An operation of a client document written as a $ref has only Key,
// Action and Pos.
type Operation struct {
	Key         string // the features op and the TANGDOWN flow of a receive operation
	Action      string // "receive" or "send"
	Channel     *Channel
	Messages    []*Message     // of Channel.Messages; all of them when the file leaves messages out
	Reply       *Reply         // nil without reply
	Pos         diagnostic.Pos // the operation key
	MessagesPos diagnostic.Pos // the messages key; Pos when it is not written
}

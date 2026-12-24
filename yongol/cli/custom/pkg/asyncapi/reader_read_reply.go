//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readReply — receive의 답: 같은 채널과 메시지 하나를 적어야 한다(AAV-009). send에는 답이 없다
package asyncapi

import "fmt"

func (r *reader) readReply(op *Operation, reply entry) {
	if reply.val == nil || op.Channel == nil || !r.inPlace(reply.val, "a reply") {
		return
	}
	if op.Action != "receive" {
		r.report(CodeOperationMessage, reply.key, fmt.Sprintf("operation %s sends, so it cannot have a reply", op.Key), "Model the client's answer as a receive operation of its own")
		return
	}
	r.checkFields(reply.val, "reply")
	channel, messages := find(reply.val, "channel"), find(reply.val, "messages")
	if channel.val == nil || messages.val == nil {
		r.report(CodeOperationMessage, reply.key, fmt.Sprintf("the reply of operation %s must name channel and messages", op.Key), "")
		return
	}
	r.onlyRef(channel.val)
	op.Reply = &Reply{Channel: r.rootChannel(channel.val), Pos: r.pos(reply.key)}
	if op.Reply.Channel == nil {
		return
	}
	if op.Reply.Channel != op.Channel {
		r.report(CodeOperationMessage, channel.key, fmt.Sprintf("the reply of operation %s is on channel %q, not on its own channel %q", op.Key, op.Reply.Channel.Key, op.Channel.Key), "The answer goes back on the connection the message came from")
		return
	}
	op.Reply.Messages = r.channelMessages(messages.val, op.Reply.Channel)
	r.checkOneMessage(messages.key, messages.val, 0, "the reply of operation "+op.Key)
}

//ff:func feature=asyncapi type=parser control=sequence
//ff:what reader.readOperationChannel — 오퍼레이션의 채널과 메시지. messages를 생략하면 채널의 모든 메시지다(빈 목록과 다르다)
package asyncapi

import "gopkg.in/yaml.v3"

func (r *reader) readOperationChannel(op *Operation, body *yaml.Node) {
	op.Channel = r.rootChannel(find(body, "channel").val)
	messages := find(body, "messages")
	if messages.val == nil && op.Channel != nil {
		op.Messages = op.Channel.Messages
		return
	}
	op.MessagesPos = r.pos(or(messages.key, body))
	op.Messages = r.channelMessages(messages.val, op.Channel)
}

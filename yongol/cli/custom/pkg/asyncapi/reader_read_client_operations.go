//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readClientOperations — 클라이언트 선언의 오퍼레이션을 읽는다. components를 가리키는 것은 이름과 action만
package asyncapi

func (r *reader) readClientOperations() {
	for _, e := range entries(find(r.root, "operations").val) {
		op := &Operation{Key: e.key.Value, Action: text(find(r.follow(e.val), "action").val), Pos: r.pos(e.key), MessagesPos: r.pos(e.key)}
		r.doc.Operations = append(r.doc.Operations, op)
		if find(e.val, "$ref").val != nil {
			continue
		}
		r.readOperationChannel(op, e.val)
		reply := find(e.val, "reply")
		if reply.val == nil {
			continue
		}
		op.Reply = &Reply{Pos: r.pos(reply.key)}
		if channel := find(reply.val, "channel").val; channel != nil {
			op.Reply.Channel = r.rootChannel(channel)
			op.Reply.Messages = r.channelMessages(find(reply.val, "messages").val, op.Reply.Channel)
		}
	}
}

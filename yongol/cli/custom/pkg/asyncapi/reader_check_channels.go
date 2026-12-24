//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkChannels — ws·wss 문서의 채널마다 쓰임, 프레임 가르기, 거절 메시지, correlationId 짝을 본다
package asyncapi

func (r *reader) checkChannels() {
	if r.doc.Role == RoleClient {
		return
	}
	if len(r.doc.Operations) == 0 {
		r.report(CodeOperationMessage, or(find(r.root, "operations").key, r.root), "the document has no operation, so the generated code would do nothing", "Add a receive or send operation for each message")
		return
	}
	for _, ch := range r.doc.Channels {
		body := find(find(r.root, "channels").val, ch.Key)
		r.readFrames(ch)
		r.readErrorMessage(ch, find(body.val, errorKey).val)
		r.checkUse(ch, body)
		r.checkCorrelations(ch)
	}
}

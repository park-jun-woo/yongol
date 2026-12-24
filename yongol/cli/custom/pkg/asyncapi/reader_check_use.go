//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkUse — 어느 오퍼레이션도 쓰지 않는 채널과 메시지(AAV-009). 조용히 버려지는 선언을 막는다
package asyncapi

import (
	"fmt"
	"slices"
)

func (r *reader) checkUse(ch *Channel, body entry) {
	if ch.ErrorMessage == nil && find(body.val, errorKey).val != nil {
		return // readErrorMessage reported the name; the message it meant would look unused
	}
	used := []*Message{ch.ErrorMessage}
	operations := 0
	for _, op := range r.doc.Operations {
		if op.Channel == ch {
			operations++
			used = append(used, op.Message(), op.ReplyMessage())
		}
	}
	if operations == 0 {
		r.report(CodeOperationMessage, body.key, fmt.Sprintf("no operation uses channel %q", ch.Key), "Add its operations or remove the channel")
		return
	}
	for _, m := range ch.Messages {
		if !slices.Contains(used, m) {
			r.report(CodeOperationMessage, find(find(body.val, "messages").val, m.Key).key, fmt.Sprintf("no operation of channel %q receives, answers with or sends message %q", ch.Key, m.Key), "Add its operation or remove the message")
		}
	}
}

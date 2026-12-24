//ff:func feature=asyncapi type=parser control=iteration dimension=1
//ff:what reader.readOperations — 서버 문서의 오퍼레이션: 이름(AAV-008), 부분집합 키, 채널, 메시지 하나, 답(AAV-009)
package asyncapi

import (
	"fmt"
	"regexp"
)

var operationName = regexp.MustCompile(`^[A-Z][A-Za-z0-9]*$`)

func (r *reader) readOperations() {
	for _, e := range entries(find(r.root, "operations").val) {
		if !operationName.MatchString(e.key.Value) {
			r.report(CodeOperationName, e.key, fmt.Sprintf("operation %q must be PascalCase", e.key.Value), "The key is the features op and the TANGDOWN flow name, such as Subscribe")
		}
		if !r.inPlace(e.val, "an operation") {
			continue
		}
		r.checkFields(e.val, "operation")
		r.onlyRef(find(e.val, "channel").val)
		op := &Operation{Key: e.key.Value, Action: text(find(e.val, "action").val), Pos: r.pos(e.key), MessagesPos: r.pos(e.key)}
		r.doc.Operations = append(r.doc.Operations, op)
		r.readOperationChannel(op, e.val)
		messages := find(e.val, "messages")
		if op.Channel != nil {
			r.checkOneMessage(or(messages.key, e.key), messages.val, len(op.Messages), "operation "+op.Key)
		}
		r.readReply(op, find(e.val, "reply"))
	}
}

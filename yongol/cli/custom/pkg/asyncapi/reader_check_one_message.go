//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkOneMessage — 오퍼레이션이나 답의 메시지는 정확히 하나(AAV-009). 풀리지 않은 참조는 따로 진단됐으니 적은 수로 센다
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

// checkOneMessage reports a messages list that does not come down to one
// message. list is nil when the key is not written; then all, the number of
// messages the channel has, counts.
func (r *reader) checkOneMessage(at, list *yaml.Node, all int, what string) {
	for _, item := range items(list) {
		r.onlyRef(item)
	}
	n, note := all, " (without messages it means every message of the channel)"
	if list != nil {
		n, note = len(items(list)), ""
	}
	if n != 1 {
		r.report(CodeOperationMessage, at, fmt.Sprintf("%s has %d messages%s; yongol needs exactly one", what, n, note), "List one message: messages: [{$ref: '#/channels/<channel>/messages/<key>'}]. Split other messages into operations of their own")
	}
}

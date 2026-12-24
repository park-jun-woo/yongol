//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.readErrorMessage — x-yongol-error가 이 채널의 메시지를 가리키고 생성 코드가 그 payload를 모두 채울 수 있는지(AAV-012)
package asyncapi

import (
	"fmt"

	"gopkg.in/yaml.v3"
)

func (r *reader) readErrorMessage(ch *Channel, name *yaml.Node) {
	if name == nil {
		return
	}
	ch.ErrorMessage, ch.ErrorPos = ch.message(text(name)), r.pos(name)
	if ch.ErrorMessage == nil {
		r.report(CodeErrorMessage, name, fmt.Sprintf("%s names %q, which is not a message of channel %q", errorKey, name.Value, ch.Key), "Write the key of one of the channel's messages")
		return
	}
	for _, e := range entries(ch.ErrorMessage.Payload.root) {
		if !annotation(e.key.Value) && !allowedInError[e.key.Value] {
			r.report(CodeErrorMessage, e.key, fmt.Sprintf("the refusal message %q cannot use %q: generated code could break it", ch.ErrorMessage.Key, e.key.Value), "Use only type, required, properties and additionalProperties")
		}
	}
	r.checkErrorProperties(ch.ErrorMessage)
}

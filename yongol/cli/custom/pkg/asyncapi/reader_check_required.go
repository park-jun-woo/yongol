//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reader.checkRequired — payload 맨 위 required의 이름은 properties에 있어야 한다(AAV-010)
package asyncapi

import "fmt"

func (r *reader) checkRequired(m *Message) {
	for _, item := range items(find(m.Payload.root, "required").val) {
		if m.Payload.Property(item.Value) == nil {
			r.report(CodePayload, item, fmt.Sprintf("payload of message %q requires %q but declares no such property", m.Key, item.Value), "Add it to the top-level properties or drop it from required")
		}
	}
}

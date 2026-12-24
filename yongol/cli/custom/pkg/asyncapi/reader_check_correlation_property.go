//ff:func feature=asyncapi type=rule control=sequence
//ff:what reader.checkCorrelationProperty — correlationId가 가리키는 속성이 있고 형이 string이나 integer 하나인지(AAV-013)
package asyncapi

import (
	"fmt"
	"slices"
)

func (r *reader) checkCorrelationProperty(m *Message) {
	c := m.CorrelationID
	if c == nil {
		return
	}
	p := m.Payload.Property(c.Property)
	if p == nil {
		r.report(CodeCorrelation, c.node, fmt.Sprintf("correlationId of message %q points to %q, which is not a top-level payload property", m.Key, c.Property), "")
		return
	}
	if !slices.Equal(p.Types, []string{"string"}) && !slices.Equal(p.Types, []string{"integer"}) {
		r.report(CodeCorrelation, c.node, fmt.Sprintf("correlation property %q of message %q must be type: string or type: integer", p.Name, m.Key), "")
	}
}

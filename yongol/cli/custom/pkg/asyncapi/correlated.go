//ff:func feature=asyncapi type=util control=sequence
//ff:what correlated — 메시지의 correlationId가 가리키는 속성. 메시지나 correlationId가 없으면 nil
package asyncapi

func correlated(m *Message) *Property {
	if m == nil || m.CorrelationID == nil {
		return nil
	}
	return m.Payload.Property(m.CorrelationID.Property)
}

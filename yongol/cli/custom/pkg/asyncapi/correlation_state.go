//ff:func feature=asyncapi type=util control=sequence
//ff:what correlationState — 메시지가 없으면 none, correlationId가 있으면 carries, 없으면 lacks
package asyncapi

func correlationState(m *Message) string {
	if m == nil {
		return "none"
	}
	if m.CorrelationID == nil {
		return "lacks"
	}
	return "carries"
}

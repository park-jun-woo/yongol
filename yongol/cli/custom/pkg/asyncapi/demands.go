//ff:func feature=asyncapi type=util control=sequence
//ff:what demands — 메시지가 correlationId 속성을 required로 요구하는가
package asyncapi

func demands(m *Message) bool {
	p := correlated(m)
	return p != nil && p.Required
}

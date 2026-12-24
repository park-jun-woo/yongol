//ff:func feature=asyncapi type=accessor control=iteration dimension=1
//ff:what Channel.message — 키가 같은 메시지. 없으면 nil
package asyncapi

func (ch *Channel) message(key string) *Message {
	for _, m := range ch.Messages {
		if m.Key == key {
			return m
		}
	}
	return nil
}

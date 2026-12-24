//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what keyed — 맥락 키(kebab)가 key인 payload 최상위 속성. 없으면 nil
package asyncapi

func keyed(p *Payload, key string) *Property {
	for i := range p.Properties {
		if p.Properties[i].Key == key {
			return &p.Properties[i]
		}
	}
	return nil
}

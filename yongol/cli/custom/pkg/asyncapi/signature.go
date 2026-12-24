//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what signature — 이름 집합에 든 속성을 payload의 원문 순서로
package asyncapi

func signature(p *Payload, names map[string]bool) []Property {
	var out []Property
	for _, prop := range p.Properties {
		if names[prop.Name] {
			out = append(out, prop)
		}
	}
	return out
}

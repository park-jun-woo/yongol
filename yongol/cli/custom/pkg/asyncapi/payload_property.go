//ff:func feature=asyncapi type=accessor control=iteration dimension=1
//ff:what Payload.Property — 이름이 같은 최상위 속성. 없으면 nil
package asyncapi

// Property returns the top-level property with the given JSON name, nil
// when the payload does not declare it.
func (p *Payload) Property(name string) *Property {
	for i := range p.Properties {
		if p.Properties[i].Name == name {
			return &p.Properties[i]
		}
	}
	return nil
}

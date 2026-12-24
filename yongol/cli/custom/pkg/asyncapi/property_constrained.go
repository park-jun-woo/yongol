//ff:func feature=asyncapi type=util control=iteration dimension=1
//ff:what Property.constrained — type·format 말고 값을 제한하는 키워드가 있는가
package asyncapi

func (p *Property) constrained() bool {
	for _, e := range entries(p.node) {
		if key := e.key.Value; key != "type" && key != "format" && !annotation(key) {
			return true
		}
	}
	return false
}

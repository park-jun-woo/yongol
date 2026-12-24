//ff:func feature=asyncapi type=accessor control=iteration dimension=1
//ff:what Document.operations — action이 같은 오퍼레이션을 원문 순서로 고른다
package asyncapi

func (d *Document) operations(action string) []*Operation {
	var out []*Operation
	for _, op := range d.Operations {
		if op.Action == action {
			out = append(out, op)
		}
	}
	return out
}

//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Document.Receives — action이 receive인 오퍼레이션(원문 순서)
package asyncapi

// Receives returns the receive operations in file order.
func (d *Document) Receives() []*Operation { return d.operations("receive") }

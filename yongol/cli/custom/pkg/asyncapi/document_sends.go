//ff:func feature=asyncapi type=accessor control=sequence
//ff:what Document.Sends — action이 send인 오퍼레이션(원문 순서)
package asyncapi

// Sends returns the send operations in file order.
func (d *Document) Sends() []*Operation { return d.operations("send") }

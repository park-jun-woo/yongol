//ff:type feature=stoa type=model
//ff:what opKey — operation을 찾는 열쇠(app, operationId)
package stoa

// opKey finds an operation: a site calls the operations of the document
// of its own app.
type opKey struct {
	App string
	ID  string
}

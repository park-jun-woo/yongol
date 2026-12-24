//ff:func feature=stoa type=util control=sequence
//ff:what opOf — 요소가 적은 op 이름의 OpenAPI operation(같은 app)
package stoa

// opOf finds the operation u names in the document of its app.
func opOf(in *input, u use) (operation, bool) {
	o, ok := in.Ops[opKey{App: u.Scope.App, ID: u.Name}]
	return o, ok
}

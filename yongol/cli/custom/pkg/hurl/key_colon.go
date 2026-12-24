//ff:func feature=hurl type=parser control=sequence
//ff:what keyColon — 키, 공백, ":", 공백. 키나 ":"가 없으면 회복 가능
package hurl

// keyColon reads a key string, spaces, ":" and spaces. Its failures are
// recoverable.
func keyColon(r *reader) (Template, *parseError) {
	key, err := recoverable(r, keyString)
	if err != nil {
		return Template{}, err
	}
	zeroOrMoreSpaces(r)
	if err := literal(r, ":"); err != nil {
		return Template{}, withRecoverable(err, true)
	}
	zeroOrMoreSpaces(r)
	return key, nil
}

//ff:func feature=hurl type=parser control=sequence
//ff:what graphQLVariablesAfter — 줄바꿈 뒤라면 variables {...} 를 선택적으로 읽는다
package hurl

// graphQLVariablesAfter tries the variables block after a newline c. It
// returns nil when c is not a newline or no block follows.
func graphQLVariablesAfter(r *reader, c rune) (*JSONValue, *parseError) {
	if c != '\n' {
		return nil, nil
	}
	v, ok, err := optional(r, graphQLVariables)
	if err != nil || !ok {
		return nil, err
	}
	return &v, nil
}

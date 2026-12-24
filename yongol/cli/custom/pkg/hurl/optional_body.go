//ff:func feature=hurl type=parser control=sequence
//ff:what optionalBody — 본문이 있으면 읽어 포인터로, 없으면 nil
package hurl

// optionalBody reads a body if one follows.
func optionalBody(r *reader) (*Value, *parseError) {
	v, ok, err := optional(r, body)
	if err != nil || !ok {
		return nil, err
	}
	return &v, nil
}

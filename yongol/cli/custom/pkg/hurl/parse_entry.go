//ff:func feature=hurl type=parser control=sequence
//ff:what entry — 요청 하나와 선택적 응답
package hurl

// parseEntry reads a request and its optional response.
func parseEntry(r *reader) (Entry, *parseError) {
	q, err := parseRequest(r)
	if err != nil {
		return Entry{}, err
	}
	p, ok, err := optional(r, parseResponse)
	if err != nil {
		return Entry{}, err
	}
	e := Entry{Request: q}
	if ok {
		e.Response = &p
	}
	return e, nil
}

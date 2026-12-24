//ff:func feature=hurl type=parser control=sequence
//ff:what request — 요청(메서드 URL 줄, 헤더, 구역, 본문). 같은 구역 두 번은 회복 불가
package hurl

// parseRequest reads the parseRequest part of an entry.
func parseRequest(r *reader) (Request, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	q := Request{Pos: r.here()}
	var err *parseError
	if q.Method, err = method(r); err != nil {
		return q, err
	}
	if _, err = oneOrMoreSpaces(r); err != nil {
		return q, err
	}
	if q.URL, err = unquotedTemplate(r); err != nil {
		return q, err
	}
	if err = lineTerminator(r); err != nil {
		return q, err
	}
	if q.Headers, err = zeroOrMore(r, parseKeyValue); err != nil {
		return q, err
	}
	if q.Sections, err = zeroOrMore(r, requestSection); err != nil {
		return q, err
	}
	if q.Body, err = optionalBody(r); err != nil {
		return q, err
	}
	if err = duplicateSection(q.Sections); err != nil {
		return q, err
	}
	ignoreRepeatedSections(r, q.Sections)
	return q, nil
}

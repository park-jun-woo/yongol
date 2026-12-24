//ff:func feature=hurl type=parser control=sequence
//ff:what response — 응답(버전 상태 줄, 헤더, 구역, 본문). "HTTP"가 없으면 회복 가능(응답 없음)
package hurl

// parseResponse reads the parseResponse part of an entry.
func parseResponse(r *reader) (Response, *parseError) {
	optionalLineTerminators(r)
	zeroOrMoreSpaces(r)
	p := Response{Pos: r.here()}
	var err *parseError
	if p.Version, err = version(r); err != nil {
		return p, err
	}
	if _, err = oneOrMoreSpaces(r); err != nil {
		return p, err
	}
	if p.Status, p.StatusAny, err = status(r); err != nil {
		return p, err
	}
	if err = lineTerminator(r); err != nil {
		return p, err
	}
	if p.Headers, err = zeroOrMore(r, parseKeyValue); err != nil {
		return p, err
	}
	if p.Sections, err = zeroOrMore(r, responseSection); err != nil {
		return p, err
	}
	if p.Body, err = optionalBody(r); err != nil {
		return p, err
	}
	ignoreRepeatedSections(r, p.Sections)
	return p, nil
}

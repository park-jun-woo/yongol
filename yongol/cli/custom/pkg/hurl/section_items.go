//ff:func feature=hurl type=parser control=selection
//ff:what sectionItems — 구역 종류에 맞는 항목들을 읽어 Section에 채운다
package hurl

// sectionItems reads the lines of section s according to its kind.
func sectionItems(r *reader, s *Section) *parseError {
	var err *parseError
	switch s.Kind {
	case SectionQuery, SectionForm, SectionCookies:
		s.Params, err = zeroOrMore(r, parseKeyValue)
	case SectionBasicAuth:
		s.Params, err = basicAuthParams(r)
	case SectionMultipart:
		s.Multipart, err = zeroOrMore(r, parseMultipartParam)
	case SectionOptions:
		s.Options, err = zeroOrMore(r, parseOption)
	case SectionCaptures:
		s.Captures, err = zeroOrMore(r, parseCapture)
	case SectionAsserts:
		s.Asserts, err = zeroOrMore(r, parseAssert)
	}
	return err
}

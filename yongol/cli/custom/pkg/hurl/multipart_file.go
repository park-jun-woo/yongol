//ff:func feature=hurl type=parser control=sequence
//ff:what multipartFile — "file,이름;" 과 선택적 내용 형식(줄 끝이 아니면)
package hurl

// multipartFile reads "file," file name ";" and, unless the line ends
// there, a content type. Without "file," it fails recoverably.
func multipartFile(r *reader) (Template, string, *parseError) {
	if err := tryLiteral(r, "file,"); err != nil {
		return Template{}, "", err
	}
	zeroOrMoreSpaces(r)
	name, err := filename(r, false)
	if err != nil {
		return Template{}, "", err
	}
	zeroOrMoreSpaces(r)
	if err := literal(r, ";"); err != nil {
		return Template{}, "", err
	}
	save := r.idx
	if lineTerminator(r) == nil {
		r.idx = save
		return name, "", nil
	}
	r.idx = save
	zeroOrMoreSpaces(r)
	ct, err := fileContentType(r)
	return name, ct, err
}

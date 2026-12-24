//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what comment — "#"부터 줄 끝 앞까지를 주석으로 읽는다("#"이 없으면 회복 가능한 실패)
package hurl

// comment reads "#" and everything up to the end of the line (newline not
// included) and returns the comment text after "#".
func comment(r *reader) (string, *parseError) {
	if err := tryLiteral(r, "#"); err != nil {
		return "", err
	}
	start := r.idx
	for !r.isEOF() && !atNewline(r) {
		r.idx++
	}
	return r.readFrom(start), nil
}

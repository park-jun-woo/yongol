//ff:func feature=style type=test-helper control=sequence
//ff:what paParser — 원문을 style.css로 토큰화해 첫 토큰에 선 파서를 만든다
package style

// paParser returns a parser over src (file "style.css") at its first token.
func paParser(src string) *parser {
	b := []byte(src)
	return &parser{sheet: &Sheet{File: "style.css", src: b, lines: lineStarts(b)}, toks: lex(b)}
}

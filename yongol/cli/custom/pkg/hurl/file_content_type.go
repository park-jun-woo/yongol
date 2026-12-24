//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what fileContentType — multipart 파일의 내용 형식(글자·숫자 / ; = -, 사이 공백 허용). 없으면 회복 불가
package hurl

import (
	"strings"
	"unicode"
)

// fileContentType reads the content type after a multipart file name:
// letters, digits and "/;=-", with inner spaces kept and trailing ones not.
func fileContentType(r *reader) (string, *parseError) {
	pos := r.here()
	var b strings.Builder
	spaces := ""
	save := r.idx
	for c, ok := r.read(); ok && (c == ' ' || unicode.IsLetter(c) || unicode.IsNumber(c) || strings.ContainsRune("/;=-", c)); c, ok = r.read() {
		if c == ' ' {
			spaces += " "
			continue
		}
		b.WriteString(spaces + string(c))
		spaces = ""
		save = r.idx
	}
	r.idx = save
	if b.Len() == 0 {
		return "", &parseError{pos: pos, kind: errFileContentType}
	}
	return b.String(), nil
}

//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what filenameContent — 이스케이프와 파일 이름 글자를 이어 읽는다(빈 글이면 끝)
package hurl

import "strings"

// filenameContent reads escapes and file name characters and returns the
// decoded text, empty when none is at the cursor.
func filenameContent(r *reader, password bool) (string, *parseError) {
	var b strings.Builder
	for {
		s, err := filenameEscapedChar(r, password)
		if err == nil {
			b.WriteString(s)
			continue
		}
		if !err.recoverable {
			return "", err
		}
		text := r.readWhile(isFilenameChar)
		if text == "" {
			return b.String(), nil
		}
		b.WriteString(text)
	}
}

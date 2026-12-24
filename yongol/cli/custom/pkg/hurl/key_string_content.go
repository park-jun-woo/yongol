//ff:func feature=hurl type=parser control=iteration dimension=1
//ff:what keyStringContent — 이스케이프와 키 글자를 이어 읽는다(빈 글이면 끝)
package hurl

import "strings"

// keyStringContent reads escapes and key characters and returns the decoded
// text, empty when none is at the cursor.
func keyStringContent(r *reader) (string, *parseError) {
	var b strings.Builder
	for {
		c, err := keyStringEscapedChar(r)
		if err == nil {
			b.WriteRune(c)
			continue
		}
		if !err.recoverable {
			return "", err
		}
		text := r.readWhile(isKeyStringChar)
		if text == "" {
			return b.String(), nil
		}
		b.WriteString(text)
	}
}

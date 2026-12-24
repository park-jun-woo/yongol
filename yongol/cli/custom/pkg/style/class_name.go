//ff:func feature=style type=util control=sequence
//ff:what className — 선택자 토큰이 정확히 클래스 하나(.이름, 붙어 있음)면 그 이름
package style

import "github.com/tdewolff/parse/v2/css"

// className returns the class name when the selector is exactly one class
// selector: "." immediately followed by an identifier, nothing else.
func className(pre []tok) (string, bool) {
	sig := significant(pre)
	if len(sig) != 2 || sig[0].tt != css.DelimToken || sig[0].text != "." || sig[1].tt != css.IdentToken || sig[1].off != sig[0].off+1 {
		return "", false
	}
	return sig[1].text, true
}

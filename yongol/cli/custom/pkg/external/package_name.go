//ff:func feature=external type=util control=sequence
//ff:what packageName — 출력 폴더 이름에서 Go 패키지 이름(소문자 글자·숫자만, 글자로 시작)
package external

import (
	"fmt"
	"go/token"
	"path/filepath"
	"strings"
	"unicode"
)

// packageName derives the Go package name from the output folder's name:
// lower case, letters and digits only (my-api → myapi). It is an error
// when nothing is left, it starts with a digit, or it is a Go keyword.
func packageName(out string) (string, error) {
	abs, err := filepath.Abs(out)
	if err != nil {
		return "", err
	}
	base := filepath.Base(abs)
	name := strings.Map(func(r rune) rune {
		if r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r)) {
			return unicode.ToLower(r)
		}
		return -1
	}, base)
	if name == "" || unicode.IsDigit(rune(name[0])) || token.IsKeyword(name) {
		return "", fmt.Errorf("output folder %q gives no Go package name (want ASCII letters and digits, starting with a letter)", base)
	}
	return name, nil
}

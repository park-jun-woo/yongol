//ff:func feature=cli type=util control=sequence
//ff:what codePrefix — 진단 코드의 SSOT 접두사: 종류 글자 앞의 글자 전부(FTP-001 → FT, 교차 코드 FTOAV-001 → FTOA). 하이픈이 없으면 빈 문자열
package cli

import "strings"

// codePrefix is the SSOT prefix of a diagnostic code: every letter before
// its kind letter, the one right before the hyphen (FTP-001 → FT, YGC-001
// → YG, the cross code FTOAV-001 → FTOA). A string with no hyphen, or
// with nothing before the kind letter, gives "". Code prefixes are
// compared whole: FTOAV-001 is not a Features (FT) code.
func codePrefix(code string) string {
	i := strings.IndexByte(code, '-')
	if i < 2 {
		return ""
	}
	return code[:i-1]
}

//ff:func feature=tangdown type=test-helper control=sequence
//ff:what pairNoCol — %+v 문자열에서 열(Col:n)을 지운다: 두 표면은 같은 줄에서 열만 다르다
package tangdown

import "regexp"

// colField matches a %+v column field.
var colField = regexp.MustCompile(`Col:\d+`)

// pairNoCol blanks every column in s, a %+v rendering: the two surfaces put
// a statement on the same line but its parts at different columns.
func pairNoCol(s string) string {
	return colField.ReplaceAllString(s, "Col:_")
}

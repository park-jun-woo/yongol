//ff:func feature=tangdown type=test-helper control=sequence
//ff:what pairString — 언어 짝 비교용으로 값을 %+v 문자열로 만든다
package tangdown

import "fmt"

// pairString formats v with %+v for comparing the outputs of a language
// pair.
func pairString(v any) string {
	return fmt.Sprintf("%+v", v)
}

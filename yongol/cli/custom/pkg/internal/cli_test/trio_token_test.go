//ff:func feature=cli type=test-helper control=sequence
//ff:what trioToken — 생성 서버가 받는 꼴의 HS256 액세스 토큰(사용자 7)을 서명한다
package cli_test

import "fmt"

// trioToken signs an access token of user 7 with role, as the generated
// server issues it.
func trioToken(secret, role string) string {
	return signClaims(secret, fmt.Sprintf(`"iss":"example.org/trio","aud":"example.org/trio","id":7,"role":%q`, role))
}

//ff:func feature=cli type=test-helper control=sequence
//ff:what trioToken — 생성 서버가 받는 꼴의 HS256 액세스 토큰(사용자 7)을 서명한다
package cli_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"
)

// trioToken signs an access token of user 7 with role, as the generated
// server issues it.
func trioToken(secret, role string) string {
	enc := base64.RawURLEncoding
	body := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." +
		enc.EncodeToString(fmt.Appendf(nil, `{"iss":"example.org/trio","aud":"example.org/trio","exp":%d,"id":7,"role":%q}`, time.Now().Add(10*time.Minute).Unix(), role))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return body + "." + enc.EncodeToString(mac.Sum(nil))
}

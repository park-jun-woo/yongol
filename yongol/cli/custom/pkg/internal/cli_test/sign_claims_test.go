//ff:func feature=cli type=test-helper control=sequence
//ff:what signClaims — 클레임(JSON 객체의 안쪽)에 10분 만료를 더해 HS256으로 서명한 토큰
package cli_test

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"time"
)

// signClaims signs a token that expires in ten minutes with claims, the
// members of a JSON object.
func signClaims(secret, claims string) string {
	enc := base64.RawURLEncoding
	body := enc.EncodeToString([]byte(`{"alg":"HS256","typ":"JWT"}`)) + "." +
		enc.EncodeToString(fmt.Appendf(nil, `{%s,"exp":%d}`, claims, time.Now().Add(10*time.Minute).Unix()))
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(body))
	return body + "." + enc.EncodeToString(mac.Sum(nil))
}

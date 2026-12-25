//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditLeak — 내용 조각에 개인키 본문이나 빌드한 사람의 홈 경로가 있으면 오류. 찾은 값은 메시지에 싣지 않는다
package cli

import (
	"bytes"
	"errors"
	"regexp"
)

// privateKey matches a PEM private key with its body, also when the line
// breaks are escaped as in JSON. A bare header, as in documents and in the
// strings of a TLS program, is not a key.
var privateKey = regexp.MustCompile(`-----BEGIN [A-Z0-9 ]{0,40}PRIVATE KEY-----(\r?\n|\\n)([A-Za-z0-9+/]{16}|Proc-Type:)`)

func auditLeak(data []byte, homes []string) error {
	if privateKey.Match(data) {
		return errors.New("holds a private key")
	}
	for _, home := range homes {
		if bytes.Contains(data, []byte(home)) {
			return errors.New("holds a personal home path")
		}
	}
	return nil
}

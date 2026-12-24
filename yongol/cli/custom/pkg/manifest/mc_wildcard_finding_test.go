//ff:func feature=manifest type=test control=sequence
//ff:what mcWildcardFinding — 블록 없음·자격 증명 끔·명시 origin은 통과, 자격 증명과 "*"는 allow_origins에서 걸린다
package manifest

import (
	"testing"
)

func TestMcWildcardFinding(t *testing.T) {
	expectFindings(t, mcWildcardFinding("c", nil))
	expectFindings(t, mcWildcardFinding("c", &CORS{AllowOrigins: []string{"*"}}))
	expectFindings(t, mcWildcardFinding("c", &CORS{AllowCredentials: true, AllowOrigins: []string{"https://a.example"}}))
	expectFindings(t, mcWildcardFinding("c", &CORS{AllowCredentials: true, AllowOrigins: []string{"https://a.example", "*"}}), "c.allow_origins")
}

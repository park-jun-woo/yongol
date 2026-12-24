//ff:func feature=cli type=util control=iteration dimension=1
//ff:what codesOf — SSOT 패키지 codes.yaml의 코드 중 이 SSOT 접두사의 것(ddl·models는 schema를 나눠 쓴다)
package cli

import (
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// codesOf returns the codes of s in codes.yaml order, keeping those with
// one of its prefixes (the schema codes.yaml holds DDL and Models). The
// whole SSOT prefix is compared (hasAnyPrefix), so a cross code is kept
// only by a prefix of four letters.
func codesOf(s *ssot) []diagnostic.CodeInfo {
	var out []diagnostic.CodeInfo
	for _, c := range s.Codes() {
		if hasAnyPrefix(c.Code, s.Prefixes) {
			out = append(out, c)
		}
	}
	return out
}

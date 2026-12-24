//ff:func feature=manifest type=helper control=iteration dimension=1
//ff:what mtTokenDuration — 실효 토큰 수명을 파싱해 돌려준다
package manifest

import (
	"time"
)

// mtTokenDuration returns the parsed effective TTL of the given token kind
// and its declaring key path. ok is false when the kind is absent or its
// TTL does not parse.
func mtTokenDuration(in *input, kind TokenKind) (d time.Duration, path string, ok bool) {
	for _, t := range in.e.Tokens {
		if t.Kind != kind {
			continue
		}
		d, err := time.ParseDuration(t.TTL)
		return d, t.Path, err == nil
	}
	return 0, "", false
}

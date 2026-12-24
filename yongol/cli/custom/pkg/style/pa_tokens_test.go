//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what paTokens — 시트의 테마 토큰을 이름·네임스페이스·키·하위·Reset·값·위치로 한 줄씩 적는다
package style

import (
	"fmt"
	"strings"
)

// paTokens formats every theme token of s, one per line.
func paTokens(s *Sheet) string {
	var b strings.Builder
	for _, k := range s.Tokens {
		fmt.Fprintf(&b, "%s ns=%s key=%s sub=%s reset=%t value=%q %d:%d value@%d:%d\n", k.Name, k.Namespace, k.Key, k.Sub, k.Reset, k.Value, k.Pos.Line, k.Pos.Col, k.ValuePos.Line, k.ValuePos.Col)
	}
	return b.String()
}

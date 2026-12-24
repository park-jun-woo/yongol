//ff:func feature=style type=test-helper control=iteration dimension=1
//ff:what paComponents — 시트의 컴포넌트를 이름·위치·@apply 위치·바이트 구간·유틸리티 글로 한 줄씩 적는다
package style

import (
	"fmt"
	"strings"
)

// paComponents formats every component of s, one per line:
// ".name line:col apply@line:col span=off-end [utility texts]".
func paComponents(s *Sheet) string {
	var b strings.Builder
	for _, c := range s.Components {
		var texts []string
		for _, u := range c.Utilities {
			texts = append(texts, u.Text)
		}
		fmt.Fprintf(&b, ".%s %d:%d apply@%d:%d span=%d-%d [%s]\n", c.Name, c.Pos.Line, c.Pos.Col, c.Apply.Line, c.Apply.Col, c.applyOff, c.applyEnd, strings.Join(texts, " "))
	}
	return b.String()
}

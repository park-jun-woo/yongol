//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what g8Filters — 필터 목록을 "이름@줄:열(인자)"를 공백으로 이은 한 줄로
package hurl

import (
	"fmt"
	"strings"
)

// g8Filters renders filters as "name@line:col(args)" joined by spaces,
// the arguments rendered by g8Values.
func g8Filters(fs []Filter) string {
	var parts []string
	for _, f := range fs {
		parts = append(parts, fmt.Sprintf("%s@%d:%d(%s)", f.Name, f.Line, f.Col, g8Values(f.Args)))
	}
	return strings.Join(parts, " ")
}

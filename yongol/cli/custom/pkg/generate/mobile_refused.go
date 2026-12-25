//ff:func feature=generate type=util control=sequence
//ff:what mobileRefused — 모바일 앱이 지킬 수 없는 계약의 오류(파일:줄:열과 이유)
package generate

import (
	"fmt"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// mobileRefused is the error of a contract the mobile generators cannot
// honour, at its place in the specs.
func mobileRefused(pos diagnostic.Pos, format string, args ...any) error {
	return fmt.Errorf("%s:%d:%d: mobile: %s", pos.File, pos.Line, pos.Col, fmt.Sprintf(format, args...))
}

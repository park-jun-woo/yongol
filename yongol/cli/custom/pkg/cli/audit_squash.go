//ff:func feature=cli type=util control=sequence
//ff:what auditSquash — 생성된 모델 do가 인자와 매개변수 이름을 맞추는 꼴(소문자, -·_ 뺌)
package cli

import "strings"

// auditSquash returns name as the generated model do compares an argument
// with a query parameter: lower case with '-' and '_' removed.
func auditSquash(name string) string {
	return strings.ToLower(strings.NewReplacer("-", "", "_", "").Replace(name))
}

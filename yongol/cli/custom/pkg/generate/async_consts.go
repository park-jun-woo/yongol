//ff:func feature=generate type=util control=iteration dimension=1
//ff:what asyncConsts — const 속성들을 이름 → 값의 JSON 객체 글로(원문 순서). const가 없는 속성은 뺀다
package generate

import (
	"strconv"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
)

// asyncConsts writes the properties that have a const as one JSON object,
// "{}" when none has.
func asyncConsts(props []asyncapi.Property) string {
	var fields []string
	for _, p := range props {
		if p.Const != nil {
			fields = append(fields, strconv.Quote(p.Name)+":"+string(p.Const))
		}
	}
	return "{" + strings.Join(fields, ",") + "}"
}

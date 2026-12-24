//ff:func feature=asyncapi type=util control=sequence
//ff:what typeLabel — 메시지에 쓰는 스키마의 형(format이 있으면 함께)
package asyncapi

import (
	"fmt"
	"strings"
)

func typeLabel(types []string, format any) string {
	label := "type " + strings.Join(types, " or ")
	if format != nil {
		label += fmt.Sprintf(" (format %v)", format)
	}
	return label
}

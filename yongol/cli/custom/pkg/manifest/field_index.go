//ff:func feature=manifest type=parser control=iteration dimension=1
//ff:what fieldIndex — 구조체 타입의 yaml 태그 이름 → 필드 번호
package manifest

import (
	"reflect"
	"strings"
)

// fieldIndex maps each yaml tag name of struct type t to its field index.
// Fields without a yaml tag are not part of the schema.
func fieldIndex(t reflect.Type) map[string]int {
	out := make(map[string]int, t.NumField())
	for i := 0; i < t.NumField(); i++ {
		name, _, _ := strings.Cut(t.Field(i).Tag.Get("yaml"), ",")
		if name == "" || name == "-" {
			continue
		}
		out[name] = i
	}
	return out
}

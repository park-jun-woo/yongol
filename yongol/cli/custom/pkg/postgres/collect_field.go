//ff:func feature=postgres type=parser control=selection
//ff:what collectField — 메시지 필드 하나(메시지 또는 메시지 목록) 안의 RangeVar를 모은다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// collectField walks one populated field: a message, or a list of
// messages. Scalar fields hold no node.
func collectField(fd protoreflect.FieldDescriptor, v protoreflect.Value, out *[]*pg.RangeVar) {
	switch {
	case fd.Message() == nil || fd.IsMap():
		return
	case fd.IsList():
		collectList(v.List(), out)
	default:
		collectRangeVars(v.Message(), out)
	}
}

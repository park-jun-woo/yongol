//ff:func feature=postgres type=parser control=sequence
//ff:what collectRangeVars — protobuf 메시지 트리를 내려가며 RangeVar를 모은다
package postgres

import (
	pg "github.com/pganalyze/pg_query_go/v6"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// collectRangeVars appends every RangeVar in the message tree m (pg_query
// nodes are protobuf messages, so one walker covers every node kind).
func collectRangeVars(m protoreflect.Message, out *[]*pg.RangeVar) {
	if rv, ok := m.Interface().(*pg.RangeVar); ok {
		*out = append(*out, rv)
		return
	}
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		collectField(fd, v, out)
		return true
	})
}

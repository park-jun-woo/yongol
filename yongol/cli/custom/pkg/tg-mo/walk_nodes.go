//ff:func feature=tgmo type=util control=sequence
//ff:what walkNodes — pg_query 파싱 트리의 모든 노드(protobuf 메시지)를 깊이 우선으로 visit에 넘긴다
package tgmo

import "google.golang.org/protobuf/reflect/protoreflect"

// walkNodes calls visit on m and then on every message below it, depth
// first: pg_query nodes are protobuf messages, so one walker covers every
// node kind.
func walkNodes(m protoreflect.Message, visit func(protoreflect.ProtoMessage)) {
	visit(m.Interface())
	m.Range(func(fd protoreflect.FieldDescriptor, v protoreflect.Value) bool {
		walkField(fd, v, visit)
		return true
	})
}

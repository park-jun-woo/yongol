//ff:func feature=tgmo type=util control=iteration dimension=1
//ff:what walkField — 채워진 필드 하나를 훑는다(메시지 하나 또는 메시지 목록, 스칼라는 노드가 없음)
package tgmo

import "google.golang.org/protobuf/reflect/protoreflect"

// walkField walks one populated field of a parse tree message: a message
// or a list of messages. Scalar and map fields hold no node.
func walkField(fd protoreflect.FieldDescriptor, v protoreflect.Value, visit func(protoreflect.ProtoMessage)) {
	if fd.Message() == nil || fd.IsMap() {
		return
	}
	if !fd.IsList() {
		walkNodes(v.Message(), visit)
		return
	}
	for i := 0; i < v.List().Len(); i++ {
		walkNodes(v.List().Get(i).Message(), visit)
	}
}

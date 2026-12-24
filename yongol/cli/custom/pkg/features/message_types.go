//ff:type feature=features type=model
//ff:what messageTypes — 메시지 필드가 쓸 수 있는 스칼라 타입(manifest 클레임과 같은 어휘)
package features

// messageTypes are the scalar types a message field may have: the type
// words the manifest claims use, without the list type.
var messageTypes = []string{"string", "int64", "int32", "bool", "uuid"}

//ff:type feature=manifest type=model
//ff:what Role — manifest 루트 roles 항목 하나(역할 id와 설명): 모든 app이 함께 쓰는 역할 어휘
package manifest

// Role is one role users can have, declared under the root roles: list.
// The vocabulary is shared by every app; an app narrows who may use it
// with <app>.roles. The reserved roles guest, signed and admin exist
// without being declared; declaring one only describes it.
type Role struct {
	ID   string `yaml:"id"`   // snake_case role id
	Desc string `yaml:"desc"` // who has the role in this project
}

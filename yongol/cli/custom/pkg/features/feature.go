//ff:type feature=features type=model
//ff:what Feature — 사용자 관점 기능 하나(id·이름·설명과 그 기능을 이루는 operation 목록, 구독하는 토픽 목록)
package features

// Feature is one user-facing feature: the unit a person approves in the
// GUI. Its ops are the machine-checked units (OpenAPI operations); its
// topics are the queue topics it subscribes to, each run by a handler.
type Feature struct {
	ID     string  `yaml:"id"`   // unique, snake_case; keys the approval lock
	Name   string  `yaml:"name"` // display name
	Desc   string  `yaml:"desc"`
	Ops    []Op    `yaml:"ops"`
	Topics []Topic `yaml:"topics"`
}

//ff:type feature=features type=model
//ff:what Topic — feature가 구독하는 토픽 하나(처리기 이름, 메시지 필드, 다루는 테이블별 CRUD, 트랜잭션 예외)
package features

// Topic is one queue topic a feature subscribes to. Handle names the
// handler endpoint (services/<feature id>/<Handle>.md, `On` + PascalCase,
// unique together with the op names); it runs once per delivered message
// with the message as its only input. Data and Transaction mean what they
// mean for an op.
type Topic struct {
	Topic       string            `yaml:"topic" json:"topic"`
	Handle      string            `yaml:"handle" json:"handle"`
	Message     map[string]string `yaml:"message" json:"message,omitempty"`         // field (snake_case) → type
	Data        map[string]CRUD   `yaml:"data" json:"data,omitempty"`               // table key → CRUD letters
	Transaction *bool             `yaml:"transaction" json:"transaction,omitempty"` // nil: automatic; false: no transaction
}

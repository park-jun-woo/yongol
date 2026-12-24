//ff:type feature=features type=model
//ff:what Op — operation 하나(operationId, "메서드 경로", 설명, 다루는 테이블별 CRUD, 공개 여부, 트랜잭션 예외, 발행 메시지)
package features

// Op is one OpenAPI operation, OpenCLI action or AsyncAPI receive operation of a feature. Data is the only place that
// ties an operation to the tables it touches: OpenAPI has no such link.
type Op struct {
	OperationID string            `yaml:"op"`                   // PascalCase operationId, unique in the file
	Path        string            `yaml:"path" list:"PathList"` // "<METHOD> /<route>", e.g. "POST /api/v1/posts", a command line, or "RECEIVE /<address>"; the first item when written as a list
	PathList    []string          `yaml:"-"`                    // path written as a list, one per door; nil when it is one string (Document.PathAt)
	Desc        string            `yaml:"desc"`
	Data        map[string]CRUD   `yaml:"data"`                  // table key → CRUD letters; empty when the op touches no table
	Public      bool              `yaml:"public"`                // no authentication required
	Transaction *bool             `yaml:"transaction"`           // nil: automatic (a write opens one); false: no transaction, each write commits at once
	Publish     []Publish         `yaml:"publish"`               // messages the op publishes
	Diagnostics []DiagnosticEntry `yaml:"diagnostics,omitempty"` // ordered, local to this operation
}

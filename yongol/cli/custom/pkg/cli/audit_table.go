//ff:type feature=cli type=model
//ff:what auditTable — 감사 자료의 테이블 하나와 그 열
package cli

type auditTable struct {
	Schema  string        `json:"schema"`
	Name    string        `json:"name"`
	Columns []auditColumn `json:"columns"`
}

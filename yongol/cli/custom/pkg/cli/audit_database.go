//ff:type feature=cli type=model
//ff:what auditDatabase — 감사 자료의 데이터베이스 하나와 그 테이블
package cli

type auditDatabase struct {
	Name   string       `json:"name"`
	Tables []auditTable `json:"tables"`
}

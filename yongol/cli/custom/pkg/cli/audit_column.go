//ff:type feature=cli type=model
//ff:what auditColumn — 감사 자료의 열 이름, DDL 타입, NULL 허용 여부
package cli

type auditColumn struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

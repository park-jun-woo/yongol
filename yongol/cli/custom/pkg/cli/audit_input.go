//ff:type feature=cli type=model
//ff:what auditInput — 사용자 입력이 저장되는 열 하나의 위치
package cli

type auditInput struct {
	Database string `json:"database"`
	Schema   string `json:"schema"`
	Table    string `json:"table"`
	Column   string `json:"column"`
}

//ff:type feature=ftpg type=model
//ff:what rule — 교차 규칙 하나(코드, 탐지 함수). 수준·요약·옛 ID·근거는 codes.yaml에
package ftpg

// rule is one Features ↔ DDL cross rule: it reads only the features
// catalog of one app and the DDL tables of each database. Every rule is
// judged in plain Go. Its level comes from the code's kind letter; its
// summary, legacy names and basis are in codes.yaml.
type rule struct {
	ID     string
	Detect func(*input) []finding
}

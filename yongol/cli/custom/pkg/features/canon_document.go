//ff:type feature=features type=model
//ff:what canonDocument — 파일 전체 해시의 입력(모든 테이블 정의, feature id → feature 해시)
package features

// canonDocument is the whole file as it enters the file hash: every table
// (used or not) sorted by key and each feature by its own hash.
type canonDocument struct {
	Tables   []canonTable      `json:"tables"`
	Features map[string]string `json:"features"`
}

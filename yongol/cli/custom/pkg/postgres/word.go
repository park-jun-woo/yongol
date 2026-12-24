//ff:type feature=postgres type=model
//ff:what word — 주석 본문의 공백 구분 낱말과 그 바이트 오프셋
package postgres

// word is a whitespace-separated word of a comment and its byte offset in
// the file.
type word struct {
	text   string
	offset int
}

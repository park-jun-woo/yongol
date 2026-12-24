//ff:type feature=postgres type=test-helper
//ff:what okBlock — 시험용: 문법서의 바른 예 코드 블록 하나(언어, specs 기준 경로, 본문)
package postgres

// okBlock is a fenced code block of a grammar document marked as a
// correct example: "```<lang> ok [path]".
type okBlock struct {
	lang string // first info word
	path string // third info word, relative to specs; "" when absent
	body string // block content, final newline included
}

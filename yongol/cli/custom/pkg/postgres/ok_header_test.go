//ff:func feature=postgres type=test-helper control=sequence
//ff:what okHeader — 시험용: 코드 블록 여는 줄이 바른 예(```<lang> ok [path])인지 보고 블록 머리를 돌려준다
package postgres

import "strings"

// okHeader reads an opening fence line "```<lang> ok [path]" and returns
// the block head (body empty); false for any other line.
func okHeader(line string) (okBlock, bool) {
	w := strings.Fields(strings.TrimPrefix(line, "```"))
	if !strings.HasPrefix(line, "```") || len(w) < 2 || w[1] != "ok" {
		return okBlock{}, false
	}
	return okBlock{lang: w[0], path: strings.Join(w[2:], "")}, true
}

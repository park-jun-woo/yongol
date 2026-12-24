//ff:func feature=postgres type=test-helper control=iteration dimension=1
//ff:what okBlocks — 시험용: 문법서에서 info string 둘째 낱말이 ok인 코드 블록을 모두 뽑는다
package postgres

import "strings"

// okBlocks returns the fenced code blocks of doc whose info string has
// "ok" as its second word, in order.
func okBlocks(doc string) []okBlock {
	var out []okBlock
	var cur *okBlock
	inBlock := false
	for _, line := range strings.SplitAfter(doc, "\n") {
		fence := strings.HasPrefix(line, "```")
		head, ok := okHeader(line)
		switch {
		case fence && inBlock:
			inBlock, cur = false, nil
		case ok:
			inBlock, out = true, append(out, head)
			cur = &out[len(out)-1]
		case fence:
			inBlock = true
		case cur != nil:
			cur.body += line
		}
	}
	return out
}

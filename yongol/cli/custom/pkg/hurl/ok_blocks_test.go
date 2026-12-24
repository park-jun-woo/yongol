//ff:func feature=hurl type=test-helper control=iteration dimension=1
//ff:what okBlocks — 마크다운에서 info string 두 번째 낱말이 ok인 코드 블록의 (경로, 내용)을 모두 뽑는다
package hurl

import "strings"

// okBlocks returns the path (third info word, "" when absent) and the
// content of every fenced code block whose second info word is "ok". A
// fence closes on a line equal to its opening backticks, so a block fenced
// with four backticks may contain "```" lines.
func okBlocks(md string) [][2]string {
	var out [][2]string
	fence, ok, path := "", false, ""
	var body strings.Builder
	for _, line := range strings.Split(md, "\n") {
		trimmed := strings.TrimSpace(line)
		switch {
		case fence == "" && strings.HasPrefix(trimmed, "```"):
			fence = trimmed[:len(trimmed)-len(strings.TrimLeft(trimmed, "`"))]
			words := append(strings.Fields(trimmed[len(fence):]), "", "", "")
			ok, path = words[1] == "ok", words[2]
			body.Reset()
		case fence != "" && trimmed == fence && ok:
			out = append(out, [2]string{path, body.String()})
			fence = ""
		case fence != "" && trimmed == fence:
			fence = ""
		case fence != "":
			body.WriteString(line + "\n")
		}
	}
	return out
}

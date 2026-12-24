//ff:func feature=manifest type=test-helper control=iteration dimension=1
//ff:what okBlocks — 문법서에서 info string 두 번째 낱말이 ok인 코드 블록(바른 예)의 본문을 뽑는다
package manifest

import (
	"regexp"
	"strings"
)

var okBlockPattern = regexp.MustCompile("(?ms)^```(\\S+) ok[^\\n]*\\n(.*?)^```$")

// okBlocks returns the bodies of the fenced blocks whose info string has
// "ok" as its second word, in document order.
func okBlocks(md string) []string {
	var out []string
	for _, m := range okBlockPattern.FindAllStringSubmatch(md, -1) {
		out = append(out, strings.TrimSuffix(m[2], "\n")+"\n")
	}
	return out
}

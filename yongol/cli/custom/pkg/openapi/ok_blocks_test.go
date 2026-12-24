//ff:func feature=openapi type=test-helper control=iteration dimension=1
//ff:what okBlocks — 마크다운에서 info string 둘째 낱말이 ok인 코드 블록을 (경로, 본문)으로 뽑는다
package openapi

import "regexp"

// okFence matches a fenced block whose info string is "<lang> ok [path]".
var okFence = regexp.MustCompile("(?ms)^```\\S+ ok(?: (\\S+))?\\n(.*?)^```$")

// okBlocks returns the "ok" code blocks of md in order, each as its
// specs-relative path ("" when the block names none) and its body.
func okBlocks(md string) [][2]string {
	var out [][2]string
	for _, m := range okFence.FindAllStringSubmatch(md, -1) {
		out = append(out, [2]string{m[1], m[2]})
	}
	return out
}

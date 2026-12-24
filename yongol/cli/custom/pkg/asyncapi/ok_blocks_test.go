//ff:func feature=asyncapi type=test-helper control=iteration dimension=1
//ff:what okBlocks — 마크다운에서 info string 둘째 낱말이 ok인 코드 블록을 (경로, 본문)으로 뽑는다
package asyncapi

import "regexp"

// okFence matches a fenced block whose info string is "<lang> ok <path>".
var okFence = regexp.MustCompile("(?ms)^```\\S+ ok (\\S+)\\n(.*?)^```$")

func okBlocks(md string) map[string]string {
	out := map[string]string{}
	for _, m := range okFence.FindAllStringSubmatch(md, -1) {
		out[m[1]] = m[2]
	}
	return out
}

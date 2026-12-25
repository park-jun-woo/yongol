//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what mobileBelow — 파일 묶음에서 prefix 아래 것만 prefix를 뗀 상대 경로로 돌려준다
package generate

import "strings"

func mobileBelow(files map[string]string, prefix string) map[string]string {
	out := map[string]string{}
	for path, src := range files {
		if rel, ok := strings.CutPrefix(path, prefix); ok {
			out[rel] = src
		}
	}
	return out
}

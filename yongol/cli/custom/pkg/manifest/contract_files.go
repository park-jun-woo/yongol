//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what contractFiles — 주어진 계약 종류들의 app 폴더 안 파일을 쉼표로 이은 글
package manifest

import "strings"

// contractFiles names the files of the given contract kinds inside an app
// folder ("api/openapi.yaml, api/opencli.yaml"), in table order.
func contractFiles(e *Effective) string {
	var files []string
	for _, c := range contracts {
		if e.Has(c.Kind) {
			files = append(files, c.File)
		}
	}
	return strings.Join(files, ", ")
}

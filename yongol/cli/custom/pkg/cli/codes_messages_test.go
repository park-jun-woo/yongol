//ff:func feature=cli type=test control=iteration dimension=1
//ff:what codesMessages — 진단의 문구를 한 줄씩 이은 글
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func codesMessages(ds []diagnostic.Diagnostic) string {
	out := ""
	for _, d := range ds {
		out += d.Message + "\n"
	}
	return out
}

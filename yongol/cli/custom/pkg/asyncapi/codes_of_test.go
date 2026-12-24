//ff:func feature=asyncapi type=test-helper control=iteration dimension=1
//ff:what codesOf — 진단의 코드들을 나온 순서로, 겹치지 않게
package asyncapi

import (
	"slices"

	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func codesOf(ds []diagnostic.Diagnostic) []string {
	var out []string
	for _, d := range ds {
		if !slices.Contains(out, d.Code) {
			out = append(out, d.Code)
		}
	}
	return out
}

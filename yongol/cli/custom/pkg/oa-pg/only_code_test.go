//ff:func feature=oapg type=test-helper control=iteration dimension=1
//ff:what onlyCode — 진단 가운데 그 코드의 것만 남긴다
package oapg

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// onlyCode keeps the diagnostics of ds with code.
func onlyCode(ds []diagnostic.Diagnostic, code string) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, d := range ds {
		if d.Code == code {
			out = append(out, d)
		}
	}
	return out
}

//ff:func feature=cli type=util control=sequence
//ff:what fixOf — 진단의 수정 제안: 진단 자신의 Advice, 없으면 그 코드의 codes.yaml fix
package cli

import "github.com/tangine/tangstd/go/pkg/diagnostic"

// fixOf is how to fix d: its own Advice, which knows the case at hand, or
// else the fix of its code in codes.yaml (fixes, from codeFixes). Every
// code has a fix, so every printed diagnostic carries a suggestion.
func fixOf(d diagnostic.Diagnostic, fixes map[string]string) string {
	if d.Advice != "" {
		return d.Advice
	}
	return fixes[d.Code]
}

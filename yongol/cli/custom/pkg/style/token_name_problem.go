//ff:func feature=style type=rule control=selection
//ff:what tokenNameProblem — 토큰 이름 하나의 문제(네임스페이스 없음, 키 없음·꼴, 모르는 하위 속성), 없으면 ""
package style

import (
	"slices"

	policy "github.com/park-jun-woo/yongol/pkg/style/internal/style"
)

// tokenNameProblem returns what is wrong with the name of t, or "".
func tokenNameProblem(t Token) string {
	if !judge(policy.CheckingCSV002, map[string]any{
		"namespace":  t.Namespace,
		"reset":      t.Reset,
		"sub":        t.Sub,
		"key":        t.Key,
		"bare":       bareNamespaces[t.Namespace],
		"kebab":      kebabRe.MatchString(t.Key),
		"recognized": slices.Contains(subProperties[t.Namespace], t.Sub),
	}) {
		return ""
	}
	switch {
	case t.Namespace == "":
		return t.Name + " is in no Tailwind v4 theme namespace and makes no utility"
	case t.Reset && t.Sub != "":
		return t.Name + " is not a namespace reset (write --" + t.Namespace + "-*: initial)"
	case t.Key == "" && !bareNamespaces[t.Namespace]:
		return t.Name + " has no key (write --" + t.Namespace + "-<name>)"
	case !t.Reset && t.Key != "" && !kebabRe.MatchString(t.Key):
		return "key " + quoteOr(t.Key) + " of " + t.Name + " is not lowercase kebab-case"
	default:
		return t.Name + ": --" + t.Sub + " is not a sub-property Tailwind reads for --" + t.Namespace + "-*"
	}
}

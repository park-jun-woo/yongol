//ff:func feature=tangdown type=rule control=selection
//ff:what publishProblem — 큐 발행 do 하나를 publish 명세와 견준다(topic 글자 그대로인지, 명세에 있는지, payload 키가 message 필드와 같은지)
package tangdown

import (
	"fmt"
	"maps"

	policy "github.com/park-jun-woo/yongol/pkg/tangdown/internal/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// publishProblem checks one queue Publish do e against specs (topic →
// message fields in kebab-case). It returns the published topic ("" when
// it is not a string literal) and what is wrong, "" when nothing is.
func publishProblem(e ast.Exec, specs map[string]map[string]bool) (string, string) {
	t, _ := ruleArg(e.Args, "topic")
	p, _ := ruleArg(e.Args, "payload")
	keys, listed := specs[t.Value]
	got := itemNames(p)
	if !judge(policy.CheckingYGV039, map[string]any{
		"literal": t.Kind == ast.StringArg,
		"listed":  listed,
		"object":  p.Kind == ast.ObjectArg,
		"keys":    maps.Equal(got, keys),
	}) {
		return t.Value, ""
	}
	switch {
	case t.Kind != ast.StringArg:
		return "", "the topic of a queue Publish is not a string literal, so it cannot be checked against the op's publish list"
	case !listed:
		return t.Value, fmt.Sprintf("topic %q is not in the publish list of the op in features", t.Value)
	default:
		return t.Value, fmt.Sprintf("payload of %q has keys %s, but the message of the publish has %s", t.Value, keyList(got), keyList(keys))
	}
}

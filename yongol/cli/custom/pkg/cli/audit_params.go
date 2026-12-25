//ff:func feature=cli type=util control=iteration dimension=1
//ff:what auditParams — do 문장이 request·query 필드를 바로 넘기는 쿼리 매개변수 이름들(batch·copyfrom, 어느 매개변수인지 갈리는 인자는 뺀다)
package cli

import (
	"strings"

	"github.com/park-jun-woo/yongol/pkg/schema"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// auditParams returns the names of the parameters of q that e fills with
// a field of one of roots, given directly as the argument value. As in
// the generated model do, the one argument of a one-parameter query goes
// to that parameter whatever its name, and otherwise names match by
// auditSquash. A parameter two arguments match, or an argument two
// parameters match, is left out; so is every :batch* and :copyfrom query,
// whose input is a list of rows.
func auditParams(e ast.Exec, q *schema.Query, roots map[string]bool) map[string]bool {
	if q.Cmd == schema.CmdCopyFrom || strings.HasPrefix(string(q.Cmd), "batch") {
		return nil
	}
	names := auditParamNames(q)
	args := map[string][]ast.DoArg{}
	for _, a := range e.Args {
		key := auditSquash(a.Name)
		if len(names) == 1 && len(e.Args) == 1 {
			key = auditSquash(names[0])
		}
		args[key] = append(args[key], a)
	}
	params := map[string][]string{}
	for _, n := range names {
		params[auditSquash(n)] = append(params[auditSquash(n)], n)
	}
	out := map[string]bool{}
	for key, ps := range params {
		as := args[key]
		if len(ps) != 1 || len(as) != 1 || (len(names) == 1 && len(e.Args) != 1) {
			continue
		}
		if a := as[0]; a.Kind == ast.CtxArg && roots[a.Value] && a.Sub != "" && a.Field == "" {
			out[ps[0]] = true
		}
	}
	return out
}

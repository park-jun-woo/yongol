//ff:func feature=tangdown type=util control=selection
//ff:what registryFunc — tangine.FuncEntry 하나를 Funcs 항목(종류 tangine.KindOf, in/out 이름 tangine.ParseUsage)으로 바꾼다
package tangdown

import (
	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// registryFunc converts the entry e registered as name: the kind from
// tangine.KindOf ("" for neither rule nor do), the in/out names from
// tangine.ParseUsage (UsageKnown false when it does not parse).
func registryFunc(name string, e tangine.FuncEntry) custom.Func {
	f := custom.Func{Name: name}
	switch tangine.KindOf(e.Fn) {
	case tangine.KindRule:
		f.Kind = custom.KindRule
	case tangine.KindDo:
		f.Kind = custom.KindDo
	}
	u, err := tangine.ParseUsage(e.Usage)
	if err != nil {
		return f
	}
	f.UsageKnown, f.In, f.Out = true, paramNames(u.In), paramNames(u.Out)
	return f
}

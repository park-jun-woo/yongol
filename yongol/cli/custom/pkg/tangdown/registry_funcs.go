//ff:func feature=tangdown type=util control=iteration dimension=1
//ff:what registryFuncs — Go 값 tangine.Registry를 Funcs 항목 목록(이름 순, 종류, in/out 이름)으로 바꾼다
package tangdown

import (
	"sort"

	"github.com/tangine/tangcore/go/pkg/custom"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// registryFuncs turns a registry linked into yongol (every tangstd package in tangineFuncs) into
// the entries custom reads from user code (registryFunc), in name order.
func registryFuncs(r tangine.Registry) []custom.Func {
	var out []custom.Func
	for name, e := range r {
		out = append(out, registryFunc(name, e))
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

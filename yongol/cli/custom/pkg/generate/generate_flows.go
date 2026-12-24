//ff:func feature=generate type=generator control=iteration dimension=1
//ff:what generateFlows — app 하나의 services TANGDOWN 패키지(디렉터리)마다 internal/tangdown/<app> 아래 Go 패키지 하나를 생성하고 op 문서의 업무 함수 자리와 tangdown 런타임 필요 여부를 돌려준다
package generate

import (
	"sort"
	"strings"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangcore/go/pkg/ast"
)

// The runtime and the check host functions share a Go module.
const tangcorePrefix = `"github.com/tangine/tangcore/go/pkg/`

// generateFlows generates every TANGDOWN package of one app's services folder
// services (<specs>/<app>/services) — one directory, one package (the
// services folder holds the resource documents, each feature folder its
// operation and event documents) — as one Go package under
// internal/tangdown/<app>/services, app being the app's Go package name
// (generatePackage). It returns the flow of every operation endpoint keyed
// by its Go function name (flowRefs) and whether the generated code
// imports a tangcore package.
func generateFlows(set *tangdown.Set, services, backend, module, app string, tx func(*ast.Document, ast.Endpoint) bool) (map[string]flowRef, bool, error) {
	flows := map[string]flowRef{}
	if set == nil {
		return flows, false, nil
	}
	groups, err := groupDocs(set.Docs, services)
	if err != nil {
		return nil, false, err
	}
	dirs := make([]string, 0, len(groups))
	for dir := range groups {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	needsTangdown := false
	for _, dir := range dirs {
		src, err := generatePackage(groups[dir], dir, backend, module, app, groups)
		if err != nil {
			return nil, false, err
		}
		needsTangdown = needsTangdown || strings.Contains(src, tangcorePrefix)
		flowRefs(groups[dir], dir, module, app, tx, flows)
	}
	return flows, needsTangdown, nil
}

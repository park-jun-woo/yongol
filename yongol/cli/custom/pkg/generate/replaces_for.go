//ff:func feature=generate type=util control=sequence
//ff:what replacesFor — 생성 go.mod의 로컬 replace: yongl이 로컬 작업 트리의 tangine·tangstd(그리고 tangdown가 필요하면 tangdown)로 빌드됐을 때만
package generate

import (
	"github.com/tangine/tangast/go/pkg/source"
	"github.com/tangine/tangauth/go/pkg/auth"
	"github.com/tangine/tangbiz/go/pkg/approve"
	"github.com/tangine/tanginfra/go/pkg/config"
	"github.com/tangine/tangmodel/go/pkg/cache"
	"github.com/tangine/tangweb/go/pkg/client"

	"github.com/tangine/tangcore/go/pkg/gen"
	"github.com/tangine/tangstd/go/pkg/errors"
	"github.com/tangine/tangine/go/pkg/tangine"
)

// replacesFor lists the replace lines of the generated go.mod: tangine,
// tangstd, and tangcore when the generated code imports it, each pointing at
// the local checkout yongl itself was built from (go.work or replace).
// Modules that came from the module cache get none: the go.mod require is
// used as is.
func replacesFor(tangdown bool) []replaceData {
	var out []replaceData
	if dir := localModuleDir(tangine.NewContext); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangine/go", dir})
	}
	if dir := localModuleDir(errors.Response); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangstd/go", dir})
	}
	if dir := localModuleDir(gen.GenerateWithOptions); tangdown && dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangcore/go", dir})
	}
	if dir := localModuleDir(cache.Init); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangmodel/go", dir})
	}
	if dir := localModuleDir(auth.Configure); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangauth/go", dir})
	}
	if dir := localModuleDir(client.Describe); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangweb/go", dir})
	}
	if dir := localModuleDir(approve.HasApprovalRole); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangbiz/go", dir})
	}
	if dir := localModuleDir(config.Get); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tanginfra/go", dir})
	}
	if dir := localModuleDir(source.MeasureFile); dir != "" {
		out = append(out, replaceData{"github.com/tangine/tangast/go", dir})
	}
	return out
}

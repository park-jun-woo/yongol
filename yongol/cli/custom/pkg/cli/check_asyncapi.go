//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkAsyncAPI — AsyncAPI 파일, app 폴더 또는 명세 폴더의 모든 메시지 계약 검사(명세 폴더면 app끼리 경로 중복도. manifest에 check 진단이 있으면 route_prefix를 알 수 없어 그 대조만 건너뛴다)
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func checkAsyncAPI(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if !isDir {
		_, ds := asyncapi.ParseFile(path)
		return ds
	}
	apps := []string{"."}
	if isFile(path, manifestFile) {
		apps = asyncAPIApps(path)
		if len(apps) == 0 {
			return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: asyncapi.CodeRead, Message: "no app with api/asyncapi.yaml"}}
		}
	}
	docs, prefixes := map[string]*asyncapi.Document{}, map[string]string{}
	eff := manifest.Resolve(specsManifest(path))
	var out []diagnostic.Diagnostic
	for _, app := range apps {
		doc, ds := asyncapi.ParseFile(filepath.Join(path, app, filepath.FromSlash(manifest.AppAsyncAPI)))
		out = append(out, ds...)
		docs[app], prefixes[app] = doc, eff.App(app).RoutePrefix
	}
	if !manifestGenerable(path) {
		return out // the route_prefix values are not known
	}
	return append(out, asyncapi.CheckApps(docs, prefixes)...)
}

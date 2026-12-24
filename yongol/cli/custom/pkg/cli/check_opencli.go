//ff:func feature=cli type=command control=iteration dimension=1
//ff:what checkOpenCLI — 명세 파일, app 폴더 또는 프로젝트의 모든 CLI 계약 검사
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/park-jun-woo/yongol/pkg/opencli"
	"github.com/park-jun-woo/yongol/pkg/yongol"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

func checkOpenCLI(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	if !isDir {
		_, ds := opencli.ParseFile(path)
		return ds
	}
	if ds, ok := checkExtension(path, yongol.KindOpenCLI, ""); ok {
		return ds
	}
	apps := []string{"."}
	if isFile(path, manifestFile) {
		apps = openCLIApps(path)
		if len(apps) == 0 {
			return []diagnostic.Diagnostic{{Pos: diagnostic.Pos{File: path}, Phase: diagnostic.PhaseParse, Level: diagnostic.LevelCheck, Code: opencli.CodeRead, Message: "no app with api/opencli.yaml"}}
		}
	}
	var docs []*opencli.Document
	var out []diagnostic.Diagnostic
	for _, app := range apps {
		doc, ds := opencli.ParseFile(filepath.Join(path, app, manifest.AppOpenCLI))
		out = append(out, ds...)
		if doc != nil {
			docs = append(docs, doc)
		}
	}
	return append(out, opencli.CheckApps(docs)...)
}

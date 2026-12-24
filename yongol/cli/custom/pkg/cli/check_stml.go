//ff:func feature=cli type=command control=sequence
//ff:what checkSTML — 프런트엔드 폴더를 파싱해 파싱되면 Check한다. 파일이면 속한 폴더 전체를 읽고 그 파일 진단만 남긴다
package cli

import (
	"path/filepath"

	"github.com/park-jun-woo/stml"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// checkSTML reads a frontend directory with stml.ParseDir and runs Check.
// For one file the whole directory it belongs to is read (rules look
// across pages, layouts, the sitemap and component contracts) and only
// that file's diagnostics are kept.
func checkSTML(path string, isDir bool, _ checkOptions) []diagnostic.Diagnostic {
	dir, only := filepath.Clean(path), ""
	if !isDir {
		dir, only = stmlSite(path)
	}
	site, diags := stml.ParseDir(dir)
	diags = inspectSource(diags, func() []diagnostic.Diagnostic { return stml.Check(site) })
	return onlyFile(diags, only)
}

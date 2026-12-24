//ff:func feature=orchestrator type=parser control=sequence
//ff:what App.readAsyncAPI — app 폴더의 api/asyncapi.yaml을 읽는다. 없으면 없는 것으로 두고 진단하지 않는다
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readAsyncAPI reads api/asyncapi.yaml of the app folder dir into a. An
// app may lack it: whether each app has a contract at all is MFV-077.
func (a *App) readAsyncAPI(dir string) []diagnostic.Diagnostic {
	path := filepath.Join(dir, filepath.FromSlash(manifest.AppAsyncAPI))
	a.Presences[KindAsyncAPI] = presenceOf(path)
	if a.Presences[KindAsyncAPI] == SSOTAbsent {
		return nil
	}
	doc, ds := asyncapi.ParseFile(path)
	a.AsyncAPI = doc
	return ds
}

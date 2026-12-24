//ff:func feature=orchestrator type=parser control=sequence
//ff:what App.readAsyncClient — asyncapi를 열지 않는 app의 api/asyncapi.yaml을 클라이언트 계약으로 읽는다. 없거나 ws·wss가 아니면 없는 것으로 둔다
package yongol

import (
	"path/filepath"

	"github.com/park-jun-woo/yongol/pkg/asyncapi"
	"github.com/park-jun-woo/yongol/pkg/manifest"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// readAsyncClient reads api/asyncapi.yaml of the app folder dir as the
// contract of a client. The app opens no door with it, so its presence is
// not recorded (Opens).
func (a *App) readAsyncClient(dir string) []diagnostic.Diagnostic {
	path := filepath.Join(dir, filepath.FromSlash(manifest.AppAsyncAPI))
	if presenceOf(path) == SSOTAbsent {
		return nil
	}
	doc, ds := asyncapi.ParseClientFile(path)
	a.AsyncAPI = doc
	return ds
}

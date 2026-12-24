//ff:type feature=generate type=model
//ff:what cliData — 명령별 TANGDOWN 진입점과 중복 없는 패키지 별칭, 서버와 함께 쓰는 프로젝트면 서버 값
package generate

import "github.com/park-jun-woo/yongol/pkg/opencli"

// cliData fills templates/cli.go.tmpl, one app's command entry point.
// Server is set when the project also has servers (manifest
// Effective.Serves): the entry point then stops on SIGTERM too and sets up
// auth and the database sessions as the servers do. Serves says that a
// flow of the app references yongol/serve, so the entry point hands
// internal/serve the operations.
type cliData struct {
	MemorySession bool
	LocalFileRoot string

	Server *mainData
	Serves bool
	Dials  bool // the app is a WebSocket client: internal/service hands it the operations

	Module   string
	DB       bool
	Document *opencli.Document
	Imports  map[string]string
	Flows    map[string]flowRef
}

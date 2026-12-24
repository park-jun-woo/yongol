//ff:func feature=orchestrator type=util control=sequence
//ff:what App.Hosts — 이 app의 TANGDOWN이 부를 수 있는 Go 패키지: 프로젝트 공용 host와 app의 내장 참조 yongol/async
package yongol

import (
	"slices"

	"github.com/tangine/tangcore/go/pkg/custom"
)

// Hosts returns the Go packages the TANGDOWN documents of a may call:
// shared (Fullstack.Custom) and, when the app has an AsyncAPI server
// document, its own built-in package yongol/async.
func (a *App) Hosts(shared []custom.Package) []custom.Package {
	if a.AsyncAPI == nil || !a.AsyncAPI.IsServer() {
		return shared
	}
	return append(slices.Clone(shared), asyncHost(a.AsyncAPI))
}

//ff:func feature=orchestrator type=util control=sequence
//ff:what Fullstack.addServeHost — 명령이 띄울 서버가 있는 프로젝트면 내장 참조 yongol/serve를 Custom에 더한다
package yongol

import "github.com/park-jun-woo/yongol/pkg/manifest"

// addServeHost adds the built-in package yongol/serve to fs.Custom when a
// command starts the servers of the project: it declares commands beside
// another contract (Effective.Serves) and has a server to start. fs.Apps
// must be read.
func (fs *Fullstack) addServeHost(eff *manifest.Effective) {
	if eff.Serves() && fs.hasServer(eff) {
		fs.Custom = append(fs.Custom, serveHost())
	}
}

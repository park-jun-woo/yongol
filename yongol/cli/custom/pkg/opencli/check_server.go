//ff:func feature=opencli type=rule control=iteration dimension=2
//ff:what CheckServer — 명령과 서버가 함께 있는 프로젝트에서 서버를 띄우는(yongol/serve의 Run) 명령이 하나도 없으면 진단
package opencli

import (
	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckServer checks a project whose servers are started by a command
// (manifest Effective.Serves): the TANGDOWN endpoint of some command of
// docs calls yongol/serve.Run. services holds the TANGDOWN documents of
// the app of each document of docs, in the same order. The finding is on
// the first contract.
func CheckServer(docs []*Document, services []*tangdown.Set) []diagnostic.Diagnostic {
	if len(docs) == 0 {
		return nil
	}
	for i, doc := range docs {
		serving := services[i].ServingOps()
		for _, cmd := range doc.Commands {
			if serving[cmd.OperationID] {
				return nil
			}
		}
	}
	d := issue(docs[0].Path, CodeServer, "no command starts the servers of this project: no TANGDOWN endpoint of a command calls yongol/serve.Run")
	d.Advice = "Add a command whose flow calls Run of yongol/serve, e.g. `<binary> serve`"
	return []diagnostic.Diagnostic{d}
}

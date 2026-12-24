//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what CheckServices — ws·wss 문서의 receive마다 업무가 하나인지(AATGV-001), 읽는 요청 키(002), 답(003), 먼저 보내는 메시지(004), 클라이언트면 프레임을 받는 업무(AAV-003)
package asyncapi

import (
	"fmt"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
	"github.com/tangine/tangstd/go/pkg/diagnostic"
)

// CheckServices compares doc, a document of ws or wss, with the TANGDOWN
// documents of its app. catalogs tells the ops that declare diagnostics in
// features.yaml: the bridge gives them request["catalog"].
func CheckServices(doc *Document, services *tangdown.Set, catalogs map[string]bool) []diagnostic.Diagnostic {
	endpoints := endpointCounts(services)
	ops := map[string]*Operation{}
	var out []diagnostic.Diagnostic
	for _, o := range doc.Receives() {
		ops[o.Key] = o
		if n := endpoints[o.Key]; n != 1 {
			out = append(out, crossIssue(o.Pos, CodeEndpoint, o.Key, fmt.Sprintf("receive operation %s requires one TANGDOWN endpoint %q, found %d", o.Key, o.Key, n), "Write one flow document with the endpoint of that name"))
			continue
		}
		out = append(out, answerFindings(o, services.OpExecs(o.Key))...)
	}
	out = append(out, reservedCatalogs(doc, catalogs)...)
	out = append(out, readFindings(ops, requestReads(doc, services), catalogs)...)
	execs := services.PackageExecs(tangdown.PathAsync)
	out = append(out, sendFindings(doc, execs)...)
	return append(out, unusedClient(doc, execs)...)
}

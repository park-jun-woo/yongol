//ff:func feature=asyncapi type=rule control=iteration dimension=1
//ff:what reservedCatalogs — 진단 목록을 선언한 op의 메시지가 catalog 속성을 가지면 맥락["request"]["catalog"]와 겹친다
package asyncapi

import "github.com/tangine/tangstd/go/pkg/diagnostic"

func reservedCatalogs(doc *Document, catalogs map[string]bool) []diagnostic.Diagnostic {
	var out []diagnostic.Diagnostic
	for _, o := range doc.Receives() {
		if p := keyed(o.Message().Payload, "catalog"); p != nil && catalogs[o.Key] {
			out = append(out, crossIssue(p.Pos, CodeRequest, o.Key, "message property "+p.Name+" of "+o.Key+" is reserved: its features op declares diagnostics, which request[\"catalog\"] holds", "Rename the property"))
		}
	}
	return out
}

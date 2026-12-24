//ff:func feature=features type=rule control=iteration dimension=2
//ff:what FTV-004 — op path가 "METHOD /경로" 꼴이 아니면 check(메서드 대문자, "/" 시작, 경로 변수 {x})
package features

import "fmt"

// ft05PathFormat finds an HTTP path of an op that pathProblem rejects.
func ft05PathFormat(doc *Document) []finding {
	var out []finding
	for _, r := range opRefs(doc) {
		for _, p := range doc.pathRefs(r.Path, r.Op) {
			if !pathCase(p.Path, p.Door != DoorHTTP) {
				continue
			}
			msg := pathProblem(p.Path)
			out = append(out, finding{Path: p.Key, Message: fmt.Sprintf("path %q: %s", p.Path, msg), Advice: `Write the path like "POST /api/v1/posts/{id}/images"`})
		}
	}
	return out
}

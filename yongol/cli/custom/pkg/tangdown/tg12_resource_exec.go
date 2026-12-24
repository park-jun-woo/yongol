//go:build ignore

// 지울 파일: 새 TANGDOWN 구조(사안은 판정만, do 인자·출력은 do 문장, 거절은 error.Response)에서 쓰지 않는다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=tangdown type=rule control=iteration dimension=2
//ff:what YGV-012 — 자원 문서 사안에 실행 간선(do/undo/run)이 있다
package tangdown

// tg12ResourceExec finds execution edges in a resource document: its
// cases are evaluated through checking, which never runs effects.
func tg12ResourceExec(d *Document) []finding {
	if d.Kind != KindResource {
		return nil
	}
	var out []finding
	for _, c := range d.AST.Cases {
		for _, e := range c.Execs {
			out = append(out, finding{Line: e.Line, Message: "a resource document case has no execution edges (한다, 되돌린다, 진행한다)", Advice: "Put effects in the flow document"})
		}
	}
	return out
}

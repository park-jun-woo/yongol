//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰)라 이 규칙은 은퇴했다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=test control=sequence
//ff:what mdb04Primary — 둘 이상 선언했는데 default가 없으면 걸린다
package manifest

import "testing"

func TestMdb04Primary(t *testing.T) {
	expectFindings(t, mdb04Primary(testInput(t, "kind: Project\n")))
	expectFindings(t, mdb04Primary(testInput(t, "backend:\n  databases:\n    a: {}\n")))
	expectFindings(t, mdb04Primary(testInput(t, "backend:\n  databases:\n    default: {}\n    a: {}\n")))
	expectFindings(t, mdb04Primary(testInput(t, "backend:\n  databases:\n    a: {}\n    b: {}\n")), "backend.databases")
}

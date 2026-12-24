//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰)라 이 규칙은 은퇴했다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=test control=sequence
//ff:what mdb03Dir — 같은 dir(정리 후)은 두 번째부터 걸린다
package manifest

import "testing"

func TestMdb03Dir(t *testing.T) {
	expectFindings(t, mdb03Dir(testInput(t, "kind: Project\n")))
	expectFindings(t, mdb03Dir(testInput(t, "backend:\n  databases:\n    default: {}\n    log: {}\n")))
	expectFindings(t, mdb03Dir(testInput(t, "backend:\n  databases:\n    a:\n      dir: db/x\n    b:\n      dir: ./db/x/\n")), "backend.databases.b.dir")
}

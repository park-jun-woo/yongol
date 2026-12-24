//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰)라 이 규칙은 은퇴했다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=test control=sequence
//ff:what mdb01Name — 이름이 [a-z][a-z0-9_]*가 아니면 걸린다
package manifest

import "testing"

func TestMdb01Name(t *testing.T) {
	expectFindings(t, mdb01Name(testInput(t, "backend:\n  databases:\n    default: {}\n    log_2: {}\n")))
	expectFindings(t, mdb01Name(testInput(t, "backend:\n  databases:\n    Bad: {}\n    default: {}\n    1x: {}\n")), "backend.databases.1x", "backend.databases.Bad")
}

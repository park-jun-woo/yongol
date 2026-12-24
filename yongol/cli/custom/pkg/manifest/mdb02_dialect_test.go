//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=test control=sequence
//ff:what mdb02Dialect — dialect가 postgres(기본값 포함)가 아니면 걸린다
package manifest

import "testing"

func TestMdb02Dialect(t *testing.T) {
	expectFindings(t, mdb02Dialect(testInput(t, "kind: Project\n")))
	expectFindings(t, mdb02Dialect(testInput(t, "backend:\n  databases:\n    default:\n      dialect: mysql\n    a:\n      dialect: postgres\n")), "backend.databases.default.dialect")
}

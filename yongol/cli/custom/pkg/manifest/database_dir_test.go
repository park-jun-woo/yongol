//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=test control=sequence
//ff:what databaseDir — default는 db, 그 밖은 db/<이름>
package manifest

import "testing"

func TestDatabaseDir(t *testing.T) {
	if got := databaseDir("default"); got != "db" {
		t.Errorf("default = %q", got)
	}
	if got := databaseDir("analytics"); got != "db/analytics" {
		t.Errorf("analytics = %q", got)
	}
}

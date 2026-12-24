//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=util control=sequence
//ff:what databaseDir — 데이터베이스 이름의 기본 DDL 폴더(default는 db, 그 밖은 db/<이름>)
package manifest

// databaseDir is the default DDL directory of a named database.
func databaseDir(name string) string {
	if name == DefaultDatabase {
		return DefaultDatabaseDir
	}
	return DefaultDatabaseDir + "/" + name
}

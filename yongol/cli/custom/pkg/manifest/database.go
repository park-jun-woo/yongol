//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:type feature=manifest type=model
//ff:what Database — 데이터베이스 하나의 선언(방언, DDL 폴더). 이름은 맵 키
package manifest

// Database declares the database under backend.databases.<name>. The name
// is the map key and must be "default": a project has one database
// (MFV-061). Connection settings and read replicas are runtime
// configuration (DATABASE_URL, ...) and are not declared here.
type Database struct {
	Dialect string `yaml:"dialect"` // postgres (default); mysql, ... later
	Dir     string `yaml:"dir"`     // DDL directory under specs/; default db (db/<name> for a name other than default, MFV-061)
}

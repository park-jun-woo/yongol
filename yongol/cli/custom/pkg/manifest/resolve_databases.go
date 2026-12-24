//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=util control=iteration dimension=1
//ff:what resolveDatabases — 선언된 데이터베이스에 방언·폴더 기본값을 채운다. 선언이 없으면 default(postgres, db)
package manifest

// resolveDatabases fills dialect and directory defaults. Without a
// backend.databases block the project has its one database, "default"
// (postgres, db/); another declared name (MFV-061) is resolved as well.
func resolveDatabases(ds map[string]*Database) map[string]EffectiveDatabase {
	out := make(map[string]EffectiveDatabase, len(ds)+1)
	if len(ds) == 0 {
		out[DefaultDatabase] = EffectiveDatabase{Name: DefaultDatabase, Dialect: DefaultDialect, Dir: DefaultDatabaseDir}
		return out
	}
	for name, d := range ds {
		var decl Database
		if d != nil {
			decl = *d
		}
		out[name] = EffectiveDatabase{Name: name, Dialect: stringOr(decl.Dialect, DefaultDialect), Dir: stringOr(decl.Dir, databaseDir(name))}
	}
	return out
}

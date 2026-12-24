//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰, MFV-049 은퇴). 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mdb02Dialect — 데이터베이스 dialect가 postgres가 아니다
package manifest

// mdb02Dialect finds an unsupported dialect (after defaults).
func mdb02Dialect(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.e.Databases) {
		d := in.e.Databases[n].Dialect
		if d == "postgres" {
			continue
		}
		out = append(out, Finding{Path: "backend.databases." + n + ".dialect", Message: "database " + quote(n) + " dialect " + quote(d) + " is not \"postgres\""})
	}
	return out
}

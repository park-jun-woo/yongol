//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰)라 이 규칙은 은퇴했다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mdb03Dir — 두 데이터베이스가 같은 dir을 쓴다
package manifest

import "path"

// mdb03Dir finds databases reusing a DDL directory already used by an earlier
// database in sorted order.
func mdb03Dir(in *input) []Finding {
	var out []Finding
	first := map[string]string{}
	for _, n := range sortedKeys(in.e.Databases) {
		d := path.Clean(in.e.Databases[n].Dir)
		o, dup := first[d]
		if !dup {
			first[d] = n
			continue
		}
		out = append(out, Finding{Path: "backend.databases." + n + ".dir", Message: "database " + quote(n) + " dir " + quote(d) + " is already used by database " + quote(o)})
	}
	return out
}

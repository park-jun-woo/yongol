//go:build ignore

// 지울 파일: DB는 manifest가 아니라 specs/dbs/<이름>/ 폴더가 정한다(backend.databases 없앰)라 이 규칙은 은퇴했다. 사용자 허가를 받아 저장소에서 뺀다.

//ff:func feature=manifest type=rule control=iteration dimension=1
//ff:what mdb01Name — 데이터베이스 이름이 [a-z][a-z0-9_]*가 아니다
package manifest

import "regexp"

var mdbNamePattern = regexp.MustCompile(`^[a-z][a-z0-9_]*$`)

// mdb01Name finds database names that cannot be Go package or folder names.
func mdb01Name(in *input) []Finding {
	var out []Finding
	for _, n := range sortedKeys(in.m.Backend.Databases) {
		if mdbNamePattern.MatchString(n) {
			continue
		}
		out = append(out, Finding{Path: "backend.databases." + n, Message: "database name " + quote(n) + " does not match [a-z][a-z0-9_]*"})
	}
	return out
}

//ff:func feature=tgmf type=test-helper control=sequence
//ff:what fixture — 시험용 manifest(역할 member, 클레임 ID·Role, auth 유무)와 TANGDOWN 문서 하나를 이어 붙인 예시 원문
package tgmf

// fixture returns an example source: a manifest with role member and
// claims ID (id:int64) and Role (role:string) under backend.auth when auth
// is true, then one TANGDOWN document at path.
func fixture(auth bool, path, doc string) string {
	m := "=== manifest.yaml\nroles:\n  - id: member\n    desc: 회원\n"
	if auth {
		m += "backend:\n  auth:\n    type: jwt\n    secret_env: JWT_SECRET\n    user_table: users\n    claims:\n      ID: id:int64\n      Role: role:string\n"
	}
	return m + "=== " + path + "\n" + doc
}

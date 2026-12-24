//ff:func feature=manifest type=test-helper control=sequence
//ff:what baseManifest — 모든 규칙을 통과하는 최소 manifest(순수 백엔드, frontend.enabled: false)에 백엔드 키를 덧붙인 원문
package manifest

// baseManifest returns a backend-only manifest (frontend.enabled: false)
// that passes every rule, with extra appended under backend: (indented two
// spaces by the caller) and tail appended at the top level.
func baseManifest(auth, extra, tail string) string {
	if auth == "" {
		auth = "  auth:\n    type: jwt\n    mode: bearer\n    secret_env: JWT_SECRET\n    user_table: users\n    claims:\n      ID: id:int64\n      Role: role:string\n"
	}
	return "apiVersion: yongol/v1\nkind: Project\nmetadata:\n  name: demo\n  version: '0.1.0'\nroles: []\nbackend:\n  module: github.com/example/demo\n  tangdown: ko\n" +
		auth + extra + "frontend:\n  enabled: false\n" + tail
}

//ff:func feature=manifest type=test control=sequence
//ff:what ma19RoleField — claims에 없는 role_field가 걸리고 auth가 없어도 걸린다
package manifest

import "testing"

func TestMa19RoleField(t *testing.T) {
	expectFindings(t, ma19RoleField(testInput(t, "backend:\n  auth:\n    claims:\n      Role: role:string\nfrontend:\n  auth:\n    role_field: Role\n")))
	expectFindings(t, ma19RoleField(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\nfrontend:\n  auth:\n    role_field: Role\n")), "frontend.auth.role_field")
	expectFindings(t, ma19RoleField(testInput(t, "frontend:\n  auth:\n    role_field: Role\n")), "frontend.auth.role_field")
	expectFindings(t, ma19RoleField(testInput(t, "frontend:\n  auth:\n    store: memory\n")))
	expectFindings(t, ma19RoleField(testInput(t, "frontend:\n  lang: ts\n")))
	expectFindings(t, ma19RoleField(testInput(t, "kind: Project\n")))
}

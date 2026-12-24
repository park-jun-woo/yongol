//ff:func feature=manifest type=test control=sequence
//ff:what ma12RoleClaimShape — 올바른 모양과 빈 타입은 통과, 어긋난 Role·Roles는 걸린다
package manifest

import "testing"

func TestMa12RoleClaimShape(t *testing.T) {
	expectFindings(t, ma12RoleClaimShape(testInput(t, "backend:\n  auth:\n    claims:\n      Role: role:string\n      Roles: roles:[]string\n")))
	expectFindings(t, ma12RoleClaimShape(testInput(t, "backend:\n  auth:\n    claims:\n      Role: role\n      Roles: roles\n")))
	expectFindings(t, ma12RoleClaimShape(testInput(t, "backend:\n  auth:\n    claims:\n      ID: id:int64\n")))
	expectFindings(t, ma12RoleClaimShape(testInput(t, "kind: Project\n")))
	expectFindings(t, ma12RoleClaimShape(testInput(t, "backend:\n  auth:\n    claims:\n      Role: role:[]string\n      Roles: roles:string\n")), "backend.auth.claims.Role", "backend.auth.claims.Roles")
}

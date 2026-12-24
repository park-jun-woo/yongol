//ff:func feature=manifest type=test control=sequence
//ff:what mm04RequiredRoles — mfa 블록이 없으면 0, signed·admin·선언할 역할 꼴은 통과, "*"·guest·꼴이 아닌 값은 걸린다
package manifest

import "testing"

func TestMm04RequiredRoles(t *testing.T) {
	expectFindings(t, mm04RequiredRoles(testInput(t, "backend:\n  module: m\n")))
	expectFindings(t, mm04RequiredRoles(testInput(t, "roles:\n  - {id: editor, desc: 글을 고치는 사용자}\nbackend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      required_roles: [signed, admin, editor]\n")))
	expectFindings(t, mm04RequiredRoles(testInput(t, "roles: []\nbackend:\n  auth:\n    type: jwt\n    claims: {ID: \"id:int64\", Role: \"role:string\"}\n    mfa:\n      required_roles: [\"*\", admin, guest, Editor, editor]\n")), "backend.auth.mfa.required_roles[0]", "backend.auth.mfa.required_roles[2]", "backend.auth.mfa.required_roles[3]", "backend.auth.mfa.required_roles[4]")
}

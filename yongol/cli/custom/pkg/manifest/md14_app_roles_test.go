//ff:func feature=manifest type=test control=sequence
//ff:what md14AppRoles — 선언한 역할·예약 역할은 통과, 빈 목록·중복·모르는 역할은 걸리고 안 쓴 키는 제한 없음
package manifest

import "testing"

func TestMd14AppRoles(t *testing.T) {
	ok := "roles:\n  - {id: staff, desc: 직원}\nadmin: {roles: [staff, admin, signed]}\npublic: {}\n"
	expectFindings(t, md14AppRoles(testInput(t, ok)))
	expectFindings(t, md14AppRoles(testInput(t, "roles: []\nadmin: {roles: []}\n")), "admin.roles")
	bad := "roles:\n  - {id: staff, desc: 직원}\nadmin: {roles: [staff, staff, editor]}\n"
	expectFindings(t, md14AppRoles(testInput(t, bad)), "admin.roles[1]", "admin.roles[2]")
}

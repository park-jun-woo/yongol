//ff:func feature=manifest type=test control=sequence
//ff:what md12AppDomains — 빈 목록과 소문자 호스트 이름이 아닌 값(스킴·포트·대문자·와일드카드·빈 값)이 걸리고 안 쓴 키는 통과
package manifest

import "testing"

func TestMd12AppDomains(t *testing.T) {
	expectFindings(t, md12AppDomains(testInput(t, "admin: {domains: [admin.example.com, localhost, xn--9n2bp8q.kr]}\npublic: {}\nshop:\n")))
	expectFindings(t, md12AppDomains(testInput(t, "admin: {domains: []}\n")), "admin.domains")
	bad := "admin:\n  domains: [https://a.example.com, a.example.com:443, Admin.example.com, '*.example.com', '', a..b, -a.example.com]\n"
	expectFindings(t, md12AppDomains(testInput(t, bad)),
		"admin.domains[0]", "admin.domains[1]", "admin.domains[2]", "admin.domains[3]", "admin.domains[4]", "admin.domains[5]", "admin.domains[6]")
}

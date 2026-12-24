//ff:func feature=manifest type=test control=sequence
//ff:what md13DomainsUnique — 한 app 안과 app끼리 같은 호스트 이름은 app 이름 순으로 두 번째부터 걸린다
package manifest

import "testing"

func TestMd13DomainsUnique(t *testing.T) {
	expectFindings(t, md13DomainsUnique(testInput(t, "admin: {domains: [admin.example.com]}\npublic: {domains: [example.com, www.example.com]}\n")))
	src := "public: {domains: [example.com]}\nadmin: {domains: [example.com, a.example.com, a.example.com]}\n"
	expectFindings(t, md13DomainsUnique(testInput(t, src)), "admin.domains[2]", "public.domains[0]")
}

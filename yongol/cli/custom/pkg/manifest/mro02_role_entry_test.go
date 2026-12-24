//ff:func feature=manifest type=test control=sequence
//ff:what mro02RoleEntry — snake_case id와 desc가 있으면 통과, 빈 id·꼴이 아닌 id·빈 desc는 걸린다
package manifest

import "testing"

func TestMro02RoleEntry(t *testing.T) {
	expectFindings(t, mro02RoleEntry(testInput(t, "roles:\n  - {id: shop_owner2, desc: 가게 주인}\n  - {id: admin, desc: 운영자}\n")))
	expectFindings(t, mro02RoleEntry(testInput(t, "roles:\n  - {id: ShopOwner, desc: 가게 주인}\n  - {desc: 이름 없음}\n  - {id: editor}\n")),
		"roles[0].id", "roles[1].id", "roles[2].desc")
}

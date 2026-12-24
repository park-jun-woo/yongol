//ff:func feature=tangdown type=test control=sequence
//ff:what Document.CaseReads — 사안의 필수·규칙 인자·근거가 읽는 키면 참, 사안이 없으면 known 거짓
package tangdown

import "testing"

func TestDocumentCaseReads(t *testing.T) {
	d := mustDoc(t, "services/a/Op.md", KindFlow, responseFlow(
		"## tangdown:규칙\n- `글 있음` 은 {value: {row: 맥락[\"posts\"]}} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n"+
			"- `잔액 없음` 은 `orgs` 를 근거로 하는 `외부`.`IsZero` 쓰는 규칙이다\n\n"+
			"## tangdown:사안\n- `확인` 의 경우에\n  1. `users` 는 필수다\n  2. `글 있음` 은 일반 규칙이다\n  3. `잔액 없음` 은 일반 규칙이다\n\n",
		"  1. {v: 1} 로 `외부`.`Run` 한다\n"))
	for _, key := range []string{"posts", "orgs", "users"} {
		if reads, known := d.CaseReads("확인", key); !reads || !known {
			t.Errorf("확인 reads %s: %v %v", key, reads, known)
		}
	}
	if reads, known := d.CaseReads("확인", "other"); reads || !known {
		t.Errorf("확인 reads other: %v %v", reads, known)
	}
	if reads, known := d.CaseReads("없음", "posts"); reads || known {
		t.Errorf("missing case: %v %v", reads, known)
	}
}

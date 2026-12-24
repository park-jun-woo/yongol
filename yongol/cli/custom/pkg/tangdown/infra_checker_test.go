//ff:func feature=tangdown type=test-helper control=sequence
//ff:what infraChecker — 자원 `자원`(../things)의 사안 셋을 판정하는 흐름 문서 원문을 만든다
package tangdown

// infraChecker returns a flow document source (subject Op) whose case 가
// checks 자원.읽기 권한 (line 21), 자원.쓰기 권한 (line 22) and
// 외부.남 권한 (line 23, a non-document alias), all as general rules next
// to the general rule 진행 (line 20).
func infraChecker() string {
	return infraFlow("- `가` 의 경우에\n" +
		"  1. `진행` 은 일반 규칙이다\n" +
		"  2. `읽기` 는 `자원`.`읽기 권한` 판정 쓰는 일반 규칙이다\n" +
		"  3. `쓰기` 는 `자원`.`쓰기 권한` 판정 쓰는 일반 규칙이다\n" +
		"  4. `남` 은 `외부`.`남 권한` 판정 쓰는 일반 규칙이다\n")
}

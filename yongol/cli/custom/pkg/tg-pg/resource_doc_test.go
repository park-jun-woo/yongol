//ff:func feature=tgpg type=test-helper control=sequence
//ff:what resourceDoc — 시험용 자원 문서(주제 table, 상태 열 status를 보는 "from → to" 전이 하나와 맥락[row][col] 규칙 하나)
package tgpg

import "fmt"

// resourceDoc returns the source of a resource document on table whose
// row key is row: one transition case "from → to" testing
// 맥락[row]["status"], and one rule reading 맥락[row][col].
func resourceDoc(table, row, col, from, to string) string {
	return fmt.Sprintf("# 시험\n\n## tangdown:주제\n- 이 문서는 `services` 의 `%s` 이다\n\n## tangdown:참조\n- `state` 는 `tangstd/state` 에서 참조한다\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `시작 상태` 는 {from: %q, current-state: 맥락[%q][\"status\"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다\n- `켜짐` 은 {value: 맥락[%q][%q]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다\n\n## tangdown:사안\n- `%s → %s` 의 경우에\n  1. `%s` 는 필수다\n  2. `시작 상태` 는 일반 규칙이다\n- `켜진 행` 의 경우에\n  1. `켜짐` 은 일반 규칙이다\n", table, from, row, row, col, from, to, row)
}

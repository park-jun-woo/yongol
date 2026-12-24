//ff:type feature=tangdown type=test-helper
//ff:what minCase — 새 꼴 시험 문서를 파싱되게 하는 최소 규칙·사안 절(번호 목록, 6줄)
package tangdown

// minCase is the smallest tangdown:규칙 + tangdown:사안 pair in the current
// grammar: rule 진행 (외부.IsNotEmpty of current-claim, body line +1) and case
// 단계 whose only general rule is 진행 (case at +4, node at +5). It reads
// only the reserved root current-claim, so it adds no profile finding.
const minCase = "## tangdown:규칙\n- `진행` 은 {value: 맥락[\"current-claim\"]} 을 기준으로 하는 `외부`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `단계` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"

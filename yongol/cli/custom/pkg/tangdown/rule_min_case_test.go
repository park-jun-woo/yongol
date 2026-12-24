//ff:type feature=tangdown type=test-helper
//ff:what ruleMinCase — 시험 문서를 파싱되게 하는 최소 사안 절
package tangdown

// ruleMinCase is the smallest tangdown:사안 section (tangdown requires one); it
// declares its rule so it adds no profile finding.
const ruleMinCase = "## tangdown:규칙\n- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n\n## tangdown:사안\n- `단계` 의 경우에\n  1. `진행` 은 일반 규칙이다\n"

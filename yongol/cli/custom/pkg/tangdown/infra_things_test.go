//ff:func feature=tangdown type=test-helper control=sequence
//ff:what infraThings — 시험용 자원 문서 `things` 원문(관리자 규칙 + 넘겨받은 사안들)을 만든다
package tangdown

// infraThings returns a resource document source things of the package
// services, one
// rule 관리자 (policy IsInRole admin on current-claim) and the tangdown:사안 items in
// cases (starting at line 12).
func infraThings(cases string) string {
	return "# 물건\n\n## tangdown:주제\n- 이 문서는 `services` 의 `things` 이다\n\n" +
		"## tangdown:참조\n- `정책` 은 `tangstd/policy` 에서 참조한다\n\n" +
		"## tangdown:규칙\n- `관리자` 는 {user: 맥락[\"current-claim\"], user-role: 맥락[\"current-claim\"][\"role\"], role: \"admin\"} 을 기준으로 하는 `정책`.`IsInRole` 쓰는 규칙이다\n\n" +
		"## tangdown:사안\n" + cases
}

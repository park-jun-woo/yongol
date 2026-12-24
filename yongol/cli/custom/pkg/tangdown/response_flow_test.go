//ff:func feature=tangdown type=test-helper control=sequence
//ff:what responseFlow — 시험용 흐름 문서 `Op` 원문(모델·response·error·외부 참조, 넘겨받은 규칙·사안 절과 업무 본문)을 만든다
package tangdown

// responseFlow returns a flow document Op of package a with the aliases
// 모델 (yongol/model), response (tangstd/response), error
// (tangstd/errors), 외부 (pkg/ext) and 자원 (..), then sections (the
// tangdown:규칙 and tangdown:사안 sections, may be empty) and the endpoint Op
// whose numbered do statements are body. With empty sections, the first
// do statement is on line 15.
func responseFlow(sections, body string) string {
	return "# 시험\n\n## tangdown:주제\n- 이 문서는 `a` 의 `Op` 이다\n\n" +
		"## tangdown:참조\n" +
		"- `모델` 은 `yongol/model` 에서 참조한다\n" +
		"- `response` 는 `tangstd/response` 에서 참조한다\n" +
		"- `error` 는 `tangstd/errors` 에서 참조한다\n" +
		"- `외부` 는 `pkg/ext` 에서 참조한다\n" +
		"- `자원` 은 `..` 에서 참조한다\n\n" +
		sections + "## tangdown:업무\n- `Op` 를 한다면\n" + body
}

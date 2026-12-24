//ff:func feature=tangdown type=test-helper control=sequence
//ff:what flowDoc — 시험용 흐름 문서 원문(주제·참조 머리 + 넘겨받은 절들)을 만든다
package tangdown

// flowDoc returns a flow document source named subject in the package a
// (services/a) with the standard aliases 모델 (yongol/model), 큐 (tangine
// queue), 인증 (tangstd auth), error (tangstd errors), a Go alias 외부, a
// user code alias 결제 (internal/pay) and a resource alias 자원 (.., the
// resource documents' package), followed by body (the remaining sections,
// starting with "## tangdown:정의" or later). body starts at line 15.
func flowDoc(subject, body string) string {
	return "# 시험\n\n## tangdown:주제\n- 이 문서는 `a` 의 `" + subject + "` 이다\n\n" +
		"## tangdown:참조\n" +
		"- `모델` 은 `yongol/model` 에서 참조한다\n" +
		"- `큐` 는 `tangstd/queue` 에서 참조한다\n" +
		"- `인증` 은 `tangstd/auth` 에서 참조한다\n" +
		"- `error` 는 `tangstd/errors` 에서 참조한다\n" +
		"- `외부` 는 `pkg/ext` 에서 참조한다\n" +
		"- `결제` 는 `internal/pay` 에서 참조한다\n" +
		"- `자원` 은 `..` 에서 참조한다\n\n" + body
}

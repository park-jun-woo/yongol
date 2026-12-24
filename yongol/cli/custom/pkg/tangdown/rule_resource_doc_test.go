//ff:func feature=tangdown type=test-helper control=sequence
//ff:what ruleResourceDoc — 시험용 자원 문서 원문(주제 머리 + 넘겨받은 절들, 6번째 줄부터)을 만든다
package tangdown

// ruleResourceDoc returns a resource document source named subject in
// the package services
// followed by body, which starts at line 6. The subject item is line 4.
func ruleResourceDoc(subject, body string) string {
	return "# 시험\n\n## tangdown:주제\n- 이 문서는 `services` 의 `" + subject + "` 이다\n\n" + body
}

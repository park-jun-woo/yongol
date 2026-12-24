//ff:func feature=oatg type=test-helper control=iteration dimension=1
//ff:what testDoc — 업무 하나(op 이름)와 그 단계로 된 시험용 op 문서 원문(단계는 11번째 줄부터)
package oatg

import "fmt"

// testDoc writes the operation document of op whose endpoint runs steps.
// It declares the aliases error, response and 모델; the first step is on
// line 11 and starts at column 6.
func testDoc(op string, steps ...string) string {
	src := "## tangdown:주제\n- 이 문서는 `post` 의 `" + op + "` 이다\n\n## tangdown:참조\n" +
		"- `error` 는 `tangstd/errors` 에서 참조한다\n" +
		"- `response` 는 `tangstd/response` 에서 참조한다\n" +
		"- `모델` 은 `yongol/model` 에서 참조한다\n\n## tangdown:업무\n- `" + op + "` 를 한다면\n"
	for i, s := range steps {
		src += fmt.Sprintf("  %d. %s\n", i+1, s)
	}
	return src
}

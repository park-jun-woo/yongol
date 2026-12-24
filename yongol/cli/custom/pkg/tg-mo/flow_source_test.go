//ff:func feature=tgmo type=test-helper control=iteration dimension=1
//ff:what flowSource — 시험용 흐름 문서 원문(services/post/GetPost.md, 모델 별칭 `모델`, 업무 GetPost의 단계들)
package tgmo

import "fmt"

// flowSource returns the source of the flow document GetPost of feature
// post, with `모델` on yongol/model and `response` on tangstd response,
// whose endpoint body is steps in order.
func flowSource(steps ...string) string {
	src := "# 조회\n\n## tangdown:주제\n- 이 문서는 `post` 의 `GetPost` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n- `response` 는 `tangstd/response` 에서 참조한다\n\n## tangdown:업무\n- `GetPost` 를 한다면\n"
	for i, s := range steps {
		src += fmt.Sprintf("  %d. %s\n", i+1, s)
	}
	return src
}

//ff:func feature=generate type=test-helper control=iteration dimension=1
//ff:what tangdownSpecs — 시험용 services(자원 문서 users, 업무 문서 account/GetMe)를 쓰고 tangdown.ParseDir로 읽는다
package generate

import (
	"testing"

	"github.com/park-jun-woo/yongol/pkg/tangdown"
)

const (
	usersDoc = "# 계정\n\n## tangdown:주제\n- 이 문서는 `services` 의 `users` 이다\n\n## tangdown:참조\n- `expression` 은 `tangstd/expression` 에서 참조한다\n\n## tangdown:규칙\n- `계정 행 있음` 은 {value: 맥락[\"users\"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다\n\n## tangdown:사안\n- `계정 있음` 의 경우에\n  1. `계정 행 있음` 은 일반 규칙이다\n"
	getMeDoc = "# 내 정보\n\n## tangdown:주제\n- 이 문서는 `account` 의 `GetMe` 이다\n\n## tangdown:참조\n- `모델` 은 `yongol/model` 에서 참조한다\n- `error` 는 `tangstd/errors` 에서 참조한다\n- `계정` 은 `..` 에서 참조한다\n\n## tangdown:업무\n- `GetMe` 를 한다면\n  1. `current-claim` 은 필수다\n  2. {id: 맥락[\"current-claim\"][\"id\"]} 로 `모델`.`UserFindByID` 해서 {result: 맥락[\"users\"]} 에 쓴다\n  3. `계정`.`계정 있음` 이 아니면 {code: 401, message: \"Account is not active\"} 로 `error`.`Response` 한다\n"
)

// tangdownSpecs writes services/users.md and services/account/GetMe.md (plus
// extra files) under a new specs folder and parses them.
func tangdownSpecs(t *testing.T, extra map[string]string) (string, *tangdown.Set) {
	t.Helper()
	files := map[string]string{"services/users.md": usersDoc, "services/account/GetMe.md": getMeDoc}
	for k, v := range extra {
		files[k] = v
	}
	specs := writeTree(t, files)
	set, diags := tangdown.ParseDir(specs, "ko")
	if len(diags) > 0 {
		t.Fatalf("parse: %v", diags)
	}
	return specs, set
}

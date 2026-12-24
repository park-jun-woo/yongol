//ff:func feature=tangdown type=test control=iteration dimension=1
//ff:what 언어 짝 진단 — 프로파일 위반을 모은 흐름·자원 문서의 한국어·영어 표면이 같은 YGV 진단(코드·줄)을 내는지 본다
package tangdown

import "testing"

// pairViolations are documents in both surfaces, line for line, that break
// the main profile rules (codes in the comments).
var pairViolations = []struct {
	path string
	kind Kind
	ko   string
	en   string
}{
	{"services/a/Run.md", KindFlow,
		"# 시험\n\n## tangdown:주제\n- 이 문서는 `a` 의 `Other` 이다\n\n## tangdown:참조\n" + // 4 YGV-001
			"- `모델` 은 `yongol/model` 에서 참조한다\n- `외부` 는 `pkg/ext` 에서 참조한다\n- `자원` 은 `..` 에서 참조한다\n- `상대` 는 `./x` 에서 참조한다\n\n" + // 7-10, YGV-020
			"## tangdown:정의\n- `신청인` 은 다음을 뜻한다\n  - `연소득` 을 가진다, 타입 Currency\n- `request` 는 10 을 뜻한다\n\n" + // 13 YGV-008, 15 YGV-028
			"## tangdown:규칙\n- `진행` 은 `외부`.`Always` 쓰는 규칙이다\n- `막힘` 은 `외부`.`always` 쓰는 규칙이다\n- `조회` 는 `모델`.`UserFindByID` 쓰는 규칙이다\n- `맨` 은 `Bare` 쓰는 규칙이다\n- `키` 는 {value: 맥락[\"Bad_Key\"]} 을 기준으로 하는 `외부`.`Always` 쓰는 규칙이다\n\n" + // 19 YGV-019, 20 YGV-021, 21 YGV-018, 22 YGV-029·032
			"## tangdown:사안\n- `단계` 의 경우에\n  1. `current-claim` 은 필수다, 타입 Text\n  2. `진행` 은 일반 규칙이다\n  3. `막힘` 은 가중치 0.8 의 반박 규칙이다\n  4. `막힘` 이면 `진행` 을 0.5의 세기로 공격한다\n  5. `조회` 는 실패를 보고하는 반박 규칙이다\n  6. `막힘` 이면 `조회` 배제한다\n\n" + // 26 YGV-009, 30 YGV-007, 31 YGV-006
			"## tangdown:업무\n- `Run` 을 한다면\n  1. `request` 는 필수다\n  2. `단계` 확신 75% 이상이면 한 번만 `외부`.`Send` 한다\n  3. `자원`.`x` 이면 `외부`.`Log` 한다\n\n" + // 35 YGV-035, 36 YGV-005, 37 YGV-023
			"## tangdown:내부\n- 매 30s 마다\n  1. `단계` 이면 `외부`.`Log` 한다\n", // 40 YGV-010; 4 YGV-013 (an endpoint and a trigger)
		"# test\n\n## tangdown:Subject\n- this document is `Other` of `a`\n\n## tangdown:See\n" +
			"- see `모델` from `yongol/model`\n- see `외부` from `pkg/ext`\n- see `자원` from `..`\n- see `상대` from `./x`\n\n" +
			"## tangdown:Definitions\n- `신청인` means\n  - has `연소득` as Currency\n- `request` means 10\n\n" +
			"## tangdown:Rules\n- `진행` uses `외부`.`Always`\n- `막힘` uses `외부`.`always`\n- `조회` uses `모델`.`UserFindByID`\n- `맨` uses `Bare`\n- `키` uses `외부`.`Always` with {value: ctx[\"Bad_Key\"]}\n\n" +
			"## tangdown:Cases\n- in case of `단계`\n  1. `current-claim` is required as Text\n  2. `진행` is a general rule\n  3. `막힘` is a counter rule qualified 0.8\n  4. `막힘` attacks `진행` with force 0.5\n  5. `조회` is a counter rule, level fail\n  6. `막힘` supersedes `조회`\n\n" +
			"## tangdown:Provides\n- provides `Run`\n  1. `request` is required\n  2. do `외부`.`Send` once when `단계` if at least 75% certain\n  3. do `외부`.`Log` when `자원`.`x`\n\n" +
			"## tangdown:Internal\n- every 30s\n  1. do `외부`.`Log` when `단계`\n"},
	{"services/things.md", KindResource,
		"# 시험\n\n## tangdown:주제\n- 이 문서는 `services` 의 `things` 이다\n\n## tangdown:참조\n- `state` 는 `tangstd/state` 에서 참조한다\n- `자원` 은 `..` 에서 참조한다\n\n" + // 8 YGV-020
			"## tangdown:규칙\n- `초안` 은 {from: \"draft\", current-state: 맥락[\"things\"][\"status\"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다\n- `활성` 은 {from: \"active\", current-state: 맥락[\"things\"][\"phase\"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다\n\n" +
			"## tangdown:사안\n- `draft → active` 의 경우에\n  1. `초안` 은 일반 규칙이다\n- `active → done` 의 경우에\n  1. `활성` 은 일반 규칙이다\n- `done → draft` 의 경우에\n  1. `초안` 은 반박 규칙이다\n\n" + // 17 YGV-016, 19 YGV-015
			"## tangdown:업무\n- `Run` 을 한다면\n  1. `draft → active` 이면 `state`.`Log` 한다\n", // 23 YGV-011
		"# test\n\n## tangdown:Subject\n- this document is `things` of `services`\n\n## tangdown:See\n- see `state` from `tangstd/state`\n- see `자원` from `..`\n\n" +
			"## tangdown:Rules\n- `초안` uses `state`.`IsCurrentState` with {from: \"draft\", current-state: ctx[\"things\"][\"status\"]}\n- `활성` uses `state`.`IsCurrentState` with {from: \"active\", current-state: ctx[\"things\"][\"phase\"]}\n\n" +
			"## tangdown:Cases\n- in case of `draft → active`\n  1. `초안` is a general rule\n- in case of `active → done`\n  1. `활성` is a general rule\n- in case of `done → draft`\n  1. `초안` is a counter rule\n\n" +
			"## tangdown:Provides\n- provides `Run`\n  1. do `state`.`Log` when `draft → active`\n"},
}

func TestPairCodes(t *testing.T) {
	for _, v := range pairViolations {
		ko, en := pairCodes(t, v.path, v.kind, v.ko, "ko"), pairCodes(t, v.path, v.kind, v.en, "en")
		if ko == "" || ko != en {
			t.Errorf("%s:\nko %s\nen %s", v.path, ko, en)
		}
	}
}

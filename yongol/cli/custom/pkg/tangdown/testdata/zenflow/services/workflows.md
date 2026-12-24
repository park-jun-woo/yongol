# 워크플로 — 권한과 상태 전이

레거시 `policy/authz.rego`의 `workflow` 자원 규칙과 `states/workflows.md` 상태도를 옮겼다.
행은 op 문서가 `맥락["workflows"]`에 미리 조회해 넣는다.
역할·조직 판정은 tangstd `policy`(`IsInRole`, `IsOwner`), 상태 판정은 `state`(`IsCurrentState`) 규칙이다.
"관리자이고 같은 조직"은 사안이 묶는다: `관리자` 가 근거이고 `다른 조직` 이 예외다.

## tangdown:주제
- 이 문서는 `services` 의 `workflows` 이다

## tangdown:참조
- `policy` 는 `tangstd/policy` 에서 참조한다
- `state` 는 `tangstd/state` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `전이 대상 있음` 은 {value: 맥락["workflows"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `기본 거부` 는 {value: true} 를 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `관리자` 는 {user: 맥락["current-claim"], user-role: 맥락["current-claim"]["role"], role: "admin"} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다
- `같은 조직` 은 {user: 맥락["current-claim"], user-id: 맥락["current-claim"]["org-id"], resource-owner: 맥락["workflows"]["org-id"]} 을 기준으로 하는 `policy`.`IsOwner` 쓰는 규칙이다
- `다른 조직` 은 {value: 맥락["workflows"]["org-id"], target: 맥락["current-claim"]["org-id"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `초안` 은 {from: "draft", current-state: 맥락["workflows"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다
- `활성` 은 {from: "active", current-state: 맥락["workflows"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다
- `일시정지` 는 {from: "paused", current-state: 맥락["workflows"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다

## tangdown:사안
- `생성 권한` 의 경우에
  1. `관리자` 는 일반 규칙이다
- `실행 권한` 의 경우에
  1. `workflows` 는 필수다
  2. `같은 조직` 은 일반 규칙이다
- `활성화 권한` 의 경우에
  1. `workflows` 는 필수다
  2. `관리자` 는 일반 규칙이다
  3. `다른 조직` 은 예외 규칙이다
  4. `다른 조직` 이면 `관리자` 무효다
- `draft → active` 의 경우에
  1. `초안` 은 일반 규칙이다
- `paused → active` 의 경우에
  1. `일시정지` 는 일반 규칙이다
- `active → paused` 의 경우에
  1. `활성` 은 일반 규칙이다
- `active → active` 의 경우에
  1. `활성` 은 일반 규칙이다
- `active → archived` 의 경우에
  1. `활성` 은 일반 규칙이다
- `워크플로 전이 가능` 의 경우에
  1. `전이 대상 있음` 은 일반 규칙이다
  2. `기본 거부` 는 예외 규칙이다
  3. `초안에서` 는 `draft → active` 판정 쓰는 예외 규칙이다
  4. `일시정지에서` 는 `paused → active` 판정 쓰는 예외 규칙이다
  5. `기본 거부` 이면 `전이 대상 있음` 무효다
  6. `초안에서` 이면 `기본 거부` 무효다
  7. `일시정지에서` 이면 `기본 거부` 무효다

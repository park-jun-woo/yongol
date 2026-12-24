## tangdown:주제

- 이 문서는 `gate` 의 `DiagnosticGate` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `check level` 는 {value: 맥락["item"]["level"], target: "check"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `outside scope` 는 {value: 맥락["item"]["selected"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `blocking-diagnostic` 의 경우에
  1. `check level` 는 일반 규칙이다
  2. `outside scope` 는 예외 규칙이다
  3. `outside scope` 면 `check level` 무효다

- `scope-blocked` 의 경우에
  1. `any blocking item` 는 맥락["diagnostics"] 의 `item` 중 하나라도 `blocking-diagnostic` 판정 쓰는 일반 규칙이다

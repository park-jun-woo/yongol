## tangdown:주제

- 이 문서는 `project` 의 `Diagnostics` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `errors found` 는 {value: 맥락["checks"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `warnings found` 는 {value: 맥락["lints"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `check failed` 의 경우에
  1. `errors found` 는 일반 규칙이다

- `lint failed` 의 경우에
  1. `warnings found` 는 일반 규칙이다

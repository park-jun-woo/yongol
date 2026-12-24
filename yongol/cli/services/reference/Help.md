## tangdown:주제

- 이 문서는 `reference` 의 `Help` 이다

## tangdown:참조

- `engine` 는 `consumer/pkg/cli` 에서 참조한다
- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `invocation error` 는 {value: 맥락["request"]["usage-error"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안

- `invalid invocation` 의 경우에
  1. `invocation error` 는 일반 규칙이다

## tangdown:업무

- `Help` 를 한다면
  1. `invalid invocation` 면 {problem: 맥락["request"]["usage-error"]} 로 `engine`.`ReportUsage` 한다
  2. `invalid invocation` 가 아니면 `engine`.`Overview` 한다

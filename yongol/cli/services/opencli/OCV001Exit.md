# OCV-001Exit

OK uses zero. Failures use exit codes from 1 to 255.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Exit` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Exit invalid exit` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OCV-001Exit success` 는 {value: 맥락["status"], target: "OK"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OCV-001Exit nonzero` 는 {value: 맥락["code"], target: 0} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OCV-001Exit failure` 는 {value: 맥락["status"], target: "OK"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OCV-001Exit below failure range` 는 {value: 맥락["code"], target: 1} 을 기준으로 하는 `expression`.`IsLessThan` 쓰는 규칙이다
- `OCV-001Exit above failure range` 는 {value: 맥락["code"], target: 255} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Exit` 의 경우에
  1. `OCV-001Exit invalid exit` 는 일반 규칙이다
  2. `OCV-001Exit success` 는 예외 규칙이다
  3. `OCV-001Exit nonzero` 는 예외 규칙이다
  4. `OCV-001Exit failure` 는 예외 규칙이다
  5. `OCV-001Exit below failure range` 는 예외 규칙이다
  6. `OCV-001Exit above failure range` 는 예외 규칙이다
  7. `OCV-001Exit success` 면 `OCV-001Exit invalid exit` 무효다
  8. `OCV-001Exit nonzero` 면 `OCV-001Exit success` 무효다
  9. `OCV-001Exit failure` 면 `OCV-001Exit invalid exit` 무효다
  10. `OCV-001Exit below failure range` 면 `OCV-001Exit failure` 무효다
  11. `OCV-001Exit above failure range` 면 `OCV-001Exit failure` 무효다

# FTOAV-003

features op public flag disagrees with the effective security of its OpenAPI operation

## tangdown:주제

- 이 문서는 `ftoa` 의 `FTOAV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTOAV003 public differs from anonymous` 는 {value: 맥락["public"], target: 맥락["anonymous"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `FTOAV003 api id is empty` 는 {value: 맥락["apiID"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `FTOAV003 feature found is false` 는 {value: 맥락["featureFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `FTOAV-003` 의 경우에
  1. `FTOAV003 public differs from anonymous` 는 일반 규칙이다
  2. `FTOAV003 api id is empty` 는 예외 규칙이다
  3. `FTOAV003 feature found is false` 는 예외 규칙이다
  4. `FTOAV003 api id is empty` 면 `FTOAV003 public differs from anonymous` 무효다
  5. `FTOAV003 feature found is false` 면 `FTOAV003 public differs from anonymous` 무효다

# OATGV-003

response do of an operation document answers with a status its operation does not declare, or sends a JSON body where the declared response has none

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGV-003 response call` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OATGV-003 status declared` 는 {value: 맥락["declared"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OATGV-003 no success status` 는 {value: 맥락["status"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OATGV-003 json absent` 는 {value: 맥락["hasJson"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `OATGV-003 no body` 는 {value: 맥락["function"], target: "NoContent"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다

## tangdown:사안

- `OATGV-003` 의 경우에
  1. `OATGV-003 response call` 는 일반 규칙이다
  2. `OATGV-003 status declared` 는 예외 규칙이다
  3. `OATGV-003 no success status` 는 예외 규칙이다
  4. `OATGV-003 json absent` 는 예외 규칙이다
  5. `OATGV-003 no body` 는 예외 규칙이다
  6. `OATGV-003 status declared` 면 `OATGV-003 response call` 무효다
  7. `OATGV-003 no success status` 면 `OATGV-003 status declared` 무효다
  8. `OATGV-003 json absent` 면 `OATGV-003 status declared` 무효다
  9. `OATGV-003 no body` 면 `OATGV-003 json absent` 무효다

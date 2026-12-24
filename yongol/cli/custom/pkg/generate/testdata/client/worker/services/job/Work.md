# 일하기

## tangdown:주제
- 이 문서는 `job` 의 `Work` 이다

## tangdown:참조
- `응답` 은 `tangstd/response` 에서 참조한다
- `오류` 는 `tangstd/errors` 에서 참조한다
- `비교` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `모르는 일` 은 {value: 맥락["request"]["subject"], target: "unknown"} 을 기준으로 하는 `비교`.`Equals` 쓰는 규칙이다

## tangdown:사안
- `일 거절` 의 경우에
  1. `모르는 일` 은 일반 규칙이다

## tangdown:업무
- `Work` 를 한다면
  1. `일 거절` 이면 {code: 422, message: "모르는 일"} 로 `오류`.`Response` 한다
  2. {payload: {outcome: "done", job: 맥락["request"]["payload"]}} 로 `응답`.`JSON` 한다

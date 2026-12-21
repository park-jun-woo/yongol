# OATGV-005

response do of an operation document leaves out a property the response schema it answers with requires

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGV005` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGV-005 required outside keys` 는 {value: 맥락["required"], list: 맥락["keys"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `OATGV-005 opaque` 는 {value: 맥락["opaque"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `OATGV-005` 의 경우에
  1. `OATGV-005 required outside keys` 는 일반 규칙이다
  2. `OATGV-005 opaque` 는 예외 규칙이다
  3. `OATGV-005 opaque` 면 `OATGV-005 required outside keys` 무효다

# OATGV-004

rejection do (errors Response) of an operation document uses a code its operation does not declare, or declares without an application/json body schema

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGV004` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGV-004 rejection` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OATGV-004 json schema` 는 {value: 맥락["hasJsonSchema"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OATGV-004 undeclared` 는 {value: 맥락["declared"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `OATGV-004` 의 경우에
  1. `OATGV-004 rejection` 는 일반 규칙이다
  2. `OATGV-004 json schema` 는 예외 규칙이다
  3. `OATGV-004 undeclared` 는 예외 규칙이다
  4. `OATGV-004 json schema` 면 `OATGV-004 rejection` 무효다
  5. `OATGV-004 undeclared` 면 `OATGV-004 json schema` 무효다

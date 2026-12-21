# OATGL-001

request input (parameter or request body property) an operation declares is read by no TANGDOWN document of its operation

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGL-001 name outside reads` 는 {value: 맥락["name"], list: 맥락["reads"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `OATGL-001 whole` 는 {value: 맥락["whole"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OATGL-001 retired` 는 {value: 맥락["retired"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `OATGL-001` 의 경우에
  1. `OATGL-001 name outside reads` 는 일반 규칙이다
  2. `OATGL-001 whole` 는 예외 규칙이다
  3. `OATGL-001 retired` 는 예외 규칙이다
  4. `OATGL-001 whole` 면 `OATGL-001 name outside reads` 무효다
  5. `OATGL-001 retired` 면 `OATGL-001 name outside reads` 무효다

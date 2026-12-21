## tangdown:주제

- 이 문서는 `csst` 의 `CSSTL001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `site inspected` 는 {value: 맥락["sites"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `class referenced` 는 {value: 맥락["referenced"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `implementation names class` 는 {value: 맥락["mentioned"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `CSSTL-001` 의 경우에
  1. `site inspected` 는 일반 규칙이다
  2. `class referenced` 는 예외 규칙이다
  3. `implementation names class` 는 예외 규칙이다
  4. `class referenced` 면 `site inspected` 무효다
  5. `implementation names class` 면 `site inspected` 무효다

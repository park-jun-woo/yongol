# OAPGV-002

request body schema leaves a property optional whose column is NOT NULL without a DEFAULT (the INSERT fails)

## tangdown:주제

- 이 문서는 `oapg` 의 `OAPGV002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OAPGV-002 notNull` 는 {value: 맥락["notNull"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGV-002 hasDefault` 는 {value: 맥락["hasDefault"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGV-002 identity` 는 {value: 맥락["identity"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGV-002 serial` 는 {value: 맥락["rawType"], pattern: "^serial"} 을 기준으로 하는 `expression`.`MatchesPattern` 쓰는 규칙이다
- `OAPGV-002 readOnly` 는 {value: 맥락["readOnly"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGV-002 required` 는 {value: 맥락["required"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OAPGV-002 not inlineProperty` 는 {value: 맥락["inlineProperty"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `OAPGV-002` 의 경우에
  1. `OAPGV-002 notNull` 는 일반 규칙이다
  2. `OAPGV-002 hasDefault` 는 예외 규칙이다
  3. `OAPGV-002 identity` 는 예외 규칙이다
  4. `OAPGV-002 serial` 는 예외 규칙이다
  5. `OAPGV-002 readOnly` 는 예외 규칙이다
  6. `OAPGV-002 required` 는 예외 규칙이다
  7. `OAPGV-002 not inlineProperty` 는 예외 규칙이다
  8. `OAPGV-002 hasDefault` 면 `OAPGV-002 notNull` 무효다
  9. `OAPGV-002 identity` 면 `OAPGV-002 notNull` 무효다
  10. `OAPGV-002 serial` 면 `OAPGV-002 notNull` 무효다
  11. `OAPGV-002 readOnly` 면 `OAPGV-002 notNull` 무효다
  12. `OAPGV-002 required` 면 `OAPGV-002 notNull` 무효다
  13. `OAPGV-002 not inlineProperty` 면 `OAPGV-002 notNull` 무효다

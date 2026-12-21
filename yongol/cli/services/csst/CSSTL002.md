## tangdown:주제

- 이 문서는 `csst` 의 `CSSTL002` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `color token` 는 {value: 맥락["namespace"], target: "color"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `color site missing` 는 {value: 맥락["sites"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `color reset` 는 {value: 맥락["reset"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `color subproperty` 는 {value: 맥락["sub"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `color key missing` 는 {value: 맥락["key"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `color referenced` 는 {value: 맥락["used"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `CSSTL-002` 의 경우에
  1. `color token` 는 일반 규칙이다
  2. `color site missing` 는 예외 규칙이다
  3. `color reset` 는 예외 규칙이다
  4. `color subproperty` 는 예외 규칙이다
  5. `color key missing` 는 예외 규칙이다
  6. `color referenced` 는 예외 규칙이다
  7. `color site missing` 면 `color token` 무효다
  8. `color reset` 면 `color token` 무효다
  9. `color subproperty` 면 `color token` 무효다
  10. `color key missing` 면 `color token` 무효다
  11. `color referenced` 면 `color token` 무효다

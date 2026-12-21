## tangdown:주제

- 이 문서는 `csst` 의 `CSSTL003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `font token` 는 {value: 맥락["namespace"], target: "font"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `font site missing` 는 {value: 맥락["sites"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `font reset` 는 {value: 맥락["reset"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `font subproperty` 는 {value: 맥락["sub"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `font key missing` 는 {value: 맥락["key"]} 을 기준으로 하는 `expression`.`IsEmpty` 쓰는 규칙이다
- `font referenced` 는 {value: 맥락["used"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `default sans` 는 {value: 맥락["key"], target: "sans"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `default mono` 는 {value: 맥락["key"], target: "mono"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다

## tangdown:사안

- `CSSTL-003` 의 경우에
  1. `font token` 는 일반 규칙이다
  2. `font site missing` 는 예외 규칙이다
  3. `font reset` 는 예외 규칙이다
  4. `font subproperty` 는 예외 규칙이다
  5. `font key missing` 는 예외 규칙이다
  6. `font referenced` 는 예외 규칙이다
  7. `default sans` 는 예외 규칙이다
  8. `default mono` 는 예외 규칙이다
  9. `font site missing` 면 `font token` 무효다
  10. `font reset` 면 `font token` 무효다
  11. `font subproperty` 면 `font token` 무효다
  12. `font key missing` 면 `font token` 무효다
  13. `font referenced` 면 `font token` 무효다
  14. `default sans` 면 `font token` 무효다
  15. `default mono` 면 `font token` 무효다

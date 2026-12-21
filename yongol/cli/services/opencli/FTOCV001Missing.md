# FTOCV-001Missing

Each feature operation needs a command in the controller.

## tangdown:주제

- 이 문서는 `opencli` 의 `FTOCV001Missing` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTOCV-001Missing feature operation` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `FTOCV-001Missing bound action` 는 {value: 맥락["actions"], key: 맥락["operation"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

## tangdown:사안

- `FTOCV-001Missing` 의 경우에
  1. `FTOCV-001Missing feature operation` 는 일반 규칙이다
  2. `FTOCV-001Missing bound action` 는 예외 규칙이다
  3. `FTOCV-001Missing bound action` 면 `FTOCV-001Missing feature operation` 무효다

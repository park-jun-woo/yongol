# OCV-001Argument

An argument needs a nonempty unique name.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Argument` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Argument invalid argument` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OCV-001Argument named argument` 는 {value: 맥락["name"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `OCV-001Argument occupied name` 는 {value: 맥락["seen"], key: 맥락["name"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Argument` 의 경우에
  1. `OCV-001Argument invalid argument` 는 일반 규칙이다
  2. `OCV-001Argument named argument` 는 예외 규칙이다
  3. `OCV-001Argument occupied name` 는 예외 규칙이다
  4. `OCV-001Argument named argument` 면 `OCV-001Argument invalid argument` 무효다
  5. `OCV-001Argument occupied name` 면 `OCV-001Argument named argument` 무효다

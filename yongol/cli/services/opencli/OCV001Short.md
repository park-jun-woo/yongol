# OCV-001Short

A shorthand must be one printable ASCII character other than dash or equals and be unused.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Short` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV-001Short invalid shorthand` 는 {value: true} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OCV-001Short printable ASCII` 는 {value: 맥락["alias"], pattern: "^[!-~]$"} 을 기준으로 하는 `expression`.`MatchesPattern` 쓰는 규칙이다
- `OCV-001Short separator` 는 {value: 맥락["alias"], list: "-,="} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `OCV-001Short occupied shorthand` 는 {value: 맥락["seen"], key: 맥락["alias"]} 을 기준으로 하는 `expression`.`HasKey` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Short` 의 경우에
  1. `OCV-001Short invalid shorthand` 는 일반 규칙이다
  2. `OCV-001Short printable ASCII` 는 예외 규칙이다
  3. `OCV-001Short separator` 는 예외 규칙이다
  4. `OCV-001Short occupied shorthand` 는 예외 규칙이다
  5. `OCV-001Short printable ASCII` 면 `OCV-001Short invalid shorthand` 무효다
  6. `OCV-001Short separator` 면 `OCV-001Short printable ASCII` 무효다
  7. `OCV-001Short occupied shorthand` 면 `OCV-001Short printable ASCII` 무효다

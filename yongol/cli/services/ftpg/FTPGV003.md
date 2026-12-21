# FTPGV-003

상태 전체를 포함하는 CHECK 후보가 있으면 그 열만 본다. 없을 때만 DEFAULT 후보를 본다. 우선하는 후보가 하나일 때 첫 상태와 기본값을 대조한다.

## tangdown:주제

- 이 문서는 `ftpg` 의 `FTPGV003` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `FTPGV003 상태 선언` 는 {value: 맥락["stateCount"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `FTPGV003 후보 불명확` 는 {value: 맥락["candidateCount"], target: 1} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `FTPGV003 기본값 후보` 는 {value: 맥락["source"], target: "DEFAULT"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `FTPGV003 열거 제약 후보 없음` 는 {value: 맥락["checkCount"], target: 0} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `FTPGV003 첫 상태와 동일` 는 {value: 맥락["defaultValue"], target: 맥락["firstState"]} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `FTPGV003 문자열 아님` 는 {value: 맥락["literal"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `FTPGV003 기본값 없음` 는 {value: 맥락["hasDefault"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `FTPGV-003` 의 경우에
  1. `FTPGV003 상태 선언` 는 일반 규칙이다
  2. `FTPGV003 후보 불명확` 는 예외 규칙이다
  3. `FTPGV003 기본값 후보` 는 예외 규칙이다
  4. `FTPGV003 열거 제약 후보 없음` 는 예외 규칙이다
  5. `FTPGV003 첫 상태와 동일` 는 예외 규칙이다
  6. `FTPGV003 문자열 아님` 는 예외 규칙이다
  7. `FTPGV003 기본값 없음` 는 예외 규칙이다
  8. `FTPGV003 후보 불명확` 면 `FTPGV003 상태 선언` 무효다
  9. `FTPGV003 기본값 후보` 면 `FTPGV003 상태 선언` 무효다
  10. `FTPGV003 열거 제약 후보 없음` 면 `FTPGV003 기본값 후보` 무효다
  11. `FTPGV003 첫 상태와 동일` 면 `FTPGV003 상태 선언` 무효다
  12. `FTPGV003 문자열 아님` 면 `FTPGV003 첫 상태와 동일` 무효다
  13. `FTPGV003 기본값 없음` 면 `FTPGV003 첫 상태와 동일` 무효다

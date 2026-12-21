# STOAV-018

조회와 실행의 data-in 값이 OpenAPI 매개변수나 요청 본문 필드의 형에 맞지 않는다. URL 문자열의 정수·숫자·논리값 변환은 매개변수에서만 허용한다.

## tangdown:주제

- 이 문서는 `stoa` 의 `STOAV018` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `STOAV018 대상 형 목록에 원본 형 없음` 은 {value: 맥락["sourceKind"], list: 맥락["targetKinds"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV018 원본 형 미확정` 은 {value: 맥락["sourceKnown"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV018 대상 형 미확정` 은 {value: 맥락["targetKnown"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV018 널 값` 은 {value: 맥락["sourceKind"], target: "null"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV018 널 미허용` 은 {value: 맥락["nullable"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV018 정수 값` 은 {value: 맥락["sourceKind"], target: "integer"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV018 숫자 미허용` 은 {value: "number", list: 맥락["targetKinds"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV018 URL 문자열` 은 {value: 맥락["urlText"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `STOAV018 문자열 외 형` 은 {value: 맥락["sourceKind"], target: "string"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `STOAV018 매개변수 외 입력` 은 {value: 맥락["parameter"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `STOAV018 정수 미허용` 은 {value: "integer", list: 맥락["targetKinds"]} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV018 조회와 실행 외 속성` 은 {value: 맥락["attribute"], list: "data-fetch,data-action"} 을 기준으로 하는 `expression`.`IsNotIn` 쓰는 규칙이다
- `STOAV018 조회 속성` 은 {value: 맥락["attribute"], target: "data-fetch"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV018 GET 요청` 은 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV018 실행 속성` 은 {value: 맥락["attribute"], target: "data-action"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `STOAV018 GET 외 요청` 은 {value: 맥락["method"], target: "GET"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `STOAV018 숫자 허용` 은 {value: "number", list: 맥락["targetKinds"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `STOAV018 논리값 허용` 은 {value: "boolean", list: 맥락["targetKinds"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다

## tangdown:사안

- `STOAV-018` 의 경우에
  1. `STOAV018 대상 형 목록에 원본 형 없음` 은 일반 규칙이다
  2. `STOAV018 원본 형 미확정` 은 예외 규칙이다
  3. `STOAV018 대상 형 미확정` 은 예외 규칙이다
  4. `STOAV018 널 값` 은 예외 규칙이다
  5. `STOAV018 널 미허용` 은 예외 규칙이다
  6. `STOAV018 정수 값` 은 예외 규칙이다
  7. `STOAV018 숫자 미허용` 은 예외 규칙이다
  8. `STOAV018 URL 문자열` 은 예외 규칙이다
  9. `STOAV018 문자열 외 형` 은 예외 규칙이다
  10. `STOAV018 매개변수 외 입력` 은 예외 규칙이다
  11. `STOAV018 정수 미허용` 은 예외 규칙이다
  12. `STOAV018 조회와 실행 외 속성` 은 예외 규칙이다
  13. `STOAV018 조회 속성` 은 예외 규칙이다
  14. `STOAV018 GET 요청` 은 예외 규칙이다
  15. `STOAV018 실행 속성` 은 예외 규칙이다
  16. `STOAV018 GET 외 요청` 은 예외 규칙이다
  17. `STOAV018 숫자 허용` 은 예외 규칙이다
  18. `STOAV018 논리값 허용` 은 예외 규칙이다
  19. `STOAV018 원본 형 미확정` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  20. `STOAV018 대상 형 미확정` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  21. `STOAV018 널 값` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  22. `STOAV018 널 미허용` 이면 `STOAV018 널 값` 무효다
  23. `STOAV018 정수 값` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  24. `STOAV018 숫자 미허용` 이면 `STOAV018 정수 값` 무효다
  25. `STOAV018 URL 문자열` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  26. `STOAV018 문자열 외 형` 이면 `STOAV018 URL 문자열` 무효다
  27. `STOAV018 매개변수 외 입력` 이면 `STOAV018 URL 문자열` 무효다
  28. `STOAV018 정수 미허용` 이면 `STOAV018 URL 문자열` 무효다
  29. `STOAV018 조회와 실행 외 속성` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  30. `STOAV018 조회 속성` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  31. `STOAV018 GET 요청` 이면 `STOAV018 조회 속성` 무효다
  32. `STOAV018 실행 속성` 이면 `STOAV018 대상 형 목록에 원본 형 없음` 무효다
  33. `STOAV018 GET 외 요청` 이면 `STOAV018 실행 속성` 무효다
  34. `STOAV018 숫자 허용` 이면 `STOAV018 정수 미허용` 무효다
  35. `STOAV018 논리값 허용` 이면 `STOAV018 정수 미허용` 무효다

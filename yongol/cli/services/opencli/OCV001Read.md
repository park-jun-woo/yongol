# OCV-001Read

명령 입력 중 옵션은 request와 query로, 위치 인자는 request로 읽는다. 루트 도움말의 usage-error와 진단 목록은 request 전용이다.

## tangdown:주제

- 이 문서는 `opencli` 의 `OCV001Read` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OCV001Read 명령 입력` 는 {value: 맥락["root"], list: "request,query"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `OCV001Read 업무 외부` 는 {value: 맥락["kind"], target: "flow"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OCV001Read 연결된 명령 없음` 는 {value: 맥락["bound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `OCV001Read 옵션` 는 {value: 맥락["input"], target: "flag"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OCV001Read 입력 선언` 는 {value: 맥락["input"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `OCV001Read 쿼리 참조` 는 {value: 맥락["root"], target: "query"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OCV001Read 진단 목록` 는 {value: 맥락["key"], target: "catalog"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OCV001Read 진단 없음` 는 {value: 맥락["catalog"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `OCV001Read 파서 오류` 는 {value: 맥락["key"], target: "usage-error"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OCV001Read 일반 명령` 는 {value: 맥락["command"], target: 맥락["help"]} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OCV001Read 도움말 명령` 는 {value: 맥락["command"], target: 맥락["help"]} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OCV001Read 다른 옵션` 는 {value: 맥락["key"], target: "usage-error"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안

- `OCV-001Read` 의 경우에
  1. `OCV001Read 명령 입력` 는 일반 규칙이다
  2. `OCV001Read 업무 외부` 는 예외 규칙이다
  3. `OCV001Read 연결된 명령 없음` 는 예외 규칙이다
  4. `OCV001Read 옵션` 는 예외 규칙이다
  5. `OCV001Read 입력 선언` 는 예외 규칙이다
  6. `OCV001Read 쿼리 참조` 는 예외 규칙이다
  7. `OCV001Read 진단 목록` 는 예외 규칙이다
  8. `OCV001Read 진단 없음` 는 예외 규칙이다
  9. `OCV001Read 파서 오류` 는 예외 규칙이다
  10. `OCV001Read 일반 명령` 는 예외 규칙이다
  11. `OCV001Read 도움말 명령` 는 예외 규칙이다
  12. `OCV001Read 다른 옵션` 는 예외 규칙이다
  13. `OCV001Read 업무 외부` 면 `OCV001Read 명령 입력` 무효다
  14. `OCV001Read 연결된 명령 없음` 면 `OCV001Read 명령 입력` 무효다
  15. `OCV001Read 옵션` 면 `OCV001Read 명령 입력` 무효다
  16. `OCV001Read 입력 선언` 면 `OCV001Read 명령 입력` 무효다
  17. `OCV001Read 쿼리 참조` 면 `OCV001Read 입력 선언` 무효다
  18. `OCV001Read 쿼리 참조` 면 `OCV001Read 진단 목록` 무효다
  19. `OCV001Read 진단 목록` 면 `OCV001Read 명령 입력` 무효다
  20. `OCV001Read 진단 없음` 면 `OCV001Read 진단 목록` 무효다
  21. `OCV001Read 파서 오류` 면 `OCV001Read 명령 입력` 무효다
  22. `OCV001Read 일반 명령` 면 `OCV001Read 파서 오류` 무효다
  23. `OCV001Read 쿼리 참조` 면 `OCV001Read 파서 오류` 무효다
  24. `OCV001Read 도움말 명령` 면 `OCV001Read 옵션` 무효다
  25. `OCV001Read 다른 옵션` 면 `OCV001Read 도움말 명령` 무효다

# OATGV-001

operation document reads request or query at a name that is no parameter or request body property of its operation

Check declared inputs against their own names and reads against their operation namespace. Fold names before comparison and retain rawName for reserved spelling.

## tangdown:주제

- 이 문서는 `oatg` 의 `OATGV001` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `OATGV-001 known input namespace` 는 {value: 맥락["closed"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `OATGV-001 declared input` 는 {value: 맥락["name"], list: 맥락["names"]} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `OATGV-001 reserved declaration` 는 {value: 맥락["rawName"], target: "catalog"} 을 기준으로 하는 `expression`.`EqualsIgnoreCase` 쓰는 규칙이다
- `OATGV-001 regular read` 는 {value: 맥락["declaration"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `OATGV-001 catalog disabled` 는 {value: 맥락["catalog"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다
- `OATGV-001 catalog read` 는 {value: 맥락["rawName"], target: "catalog"} 을 기준으로 하는 `expression`.`Equals` 쓰는 규칙이다
- `OATGV-001 not request` 는 {value: 맥락["root"], target: "request"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `OATGV-001 input declaration` 는 {value: 맥락["declaration"]} 을 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다

## tangdown:사안

- `OATGV-001` 의 경우에
  1. `OATGV-001 known input namespace` 는 일반 규칙이다
  2. `OATGV-001 declared input` 는 예외 규칙이다
  3. `OATGV-001 reserved declaration` 는 예외 규칙이다
  4. `OATGV-001 regular read` 는 예외 규칙이다
  5. `OATGV-001 catalog disabled` 는 예외 규칙이다
  6. `OATGV-001 catalog read` 는 예외 규칙이다
  7. `OATGV-001 not request` 는 예외 규칙이다
  8. `OATGV-001 input declaration` 는 예외 규칙이다
  9. `OATGV-001 declared input` 면 `OATGV-001 known input namespace` 무효다
  10. `OATGV-001 reserved declaration` 면 `OATGV-001 declared input` 무효다
  11. `OATGV-001 regular read` 면 `OATGV-001 reserved declaration` 무효다
  12. `OATGV-001 catalog disabled` 면 `OATGV-001 reserved declaration` 무효다
  13. `OATGV-001 catalog read` 면 `OATGV-001 known input namespace` 무효다
  14. `OATGV-001 not request` 면 `OATGV-001 catalog read` 무효다
  15. `OATGV-001 input declaration` 면 `OATGV-001 catalog read` 무효다
  16. `OATGV-001 catalog disabled` 면 `OATGV-001 catalog read` 무효다

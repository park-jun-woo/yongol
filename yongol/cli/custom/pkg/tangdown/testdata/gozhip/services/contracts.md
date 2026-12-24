# 계약 — 권한과 상태 전이

gozhip `specs/admin/policy/authz.rego`의 `contract` 규칙(관리자만)과 `states/contracts.md` 상태도를 옮겼다.
상태를 바꾸는 operation(`UpdateContractStatus`)이 목표 상태를 요청으로 받으므로, 전이마다 목표도 함께 본다:
현재 상태(`state`.`IsCurrentState`)가 근거이고, 요청 목표가 그 전이의 목표가 아니면(`expression`.`NotEquals`) 예외다.
역할 판정은 tangstd `policy`.`IsInRole`이다.

## tangdown:주제
- 이 문서는 `services` 의 `contracts` 이다

## tangdown:참조
- `policy` 는 `tangstd/policy` 에서 참조한다
- `state` 는 `tangstd/state` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `전이 대상 있음` 은 {value: 맥락["contracts"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `기본 거부` 는 {value: true} 를 기준으로 하는 `expression`.`IsTrue` 쓰는 규칙이다
- `관리자` 는 {user: 맥락["current-claim"], user-role: 맥락["current-claim"]["role"], role: "admin"} 을 기준으로 하는 `policy`.`IsInRole` 쓰는 규칙이다
- `계약됨` 은 {from: "contracted", current-state: 맥락["contracts"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다
- `입주` 는 {from: "occupied", current-state: 맥락["contracts"]["status"]} 을 기준으로 하는 `state`.`IsCurrentState` 쓰는 규칙이다
- `입주 요청 아님` 은 {value: 맥락["request"]["status"], target: "occupied"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `만료 요청 아님` 은 {value: 맥락["request"]["status"], target: "expired"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다
- `해지 요청 아님` 은 {value: 맥락["request"]["status"], target: "terminated"} 을 기준으로 하는 `expression`.`NotEquals` 쓰는 규칙이다

## tangdown:사안
- `계약 관리 권한` 의 경우에
  1. `관리자` 는 일반 규칙이다
- `contracted → occupied` 의 경우에
  1. `계약됨` 은 일반 규칙이다
  2. `입주 요청 아님` 은 예외 규칙이다
  3. `입주 요청 아님` 이면 `계약됨` 무효다
- `occupied → expired` 의 경우에
  1. `입주` 는 일반 규칙이다
  2. `만료 요청 아님` 은 예외 규칙이다
  3. `만료 요청 아님` 이면 `입주` 무효다
- `occupied → terminated` 의 경우에
  1. `입주` 는 일반 규칙이다
  2. `해지 요청 아님` 은 예외 규칙이다
  3. `해지 요청 아님` 이면 `입주` 무효다
- `contracted → terminated` 의 경우에
  1. `계약됨` 은 일반 규칙이다
  2. `해지 요청 아님` 은 예외 규칙이다
  3. `해지 요청 아님` 이면 `계약됨` 무효다
- `계약 전이 가능` 의 경우에
  1. `전이 대상 있음` 은 일반 규칙이다
  2. `기본 거부` 는 예외 규칙이다
  3. `입주로` 는 `contracted → occupied` 판정 쓰는 예외 규칙이다
  4. `만료로` 는 `occupied → expired` 판정 쓰는 예외 규칙이다
  5. `입주 중 해지` 는 `occupied → terminated` 판정 쓰는 예외 규칙이다
  6. `입주 전 해지` 는 `contracted → terminated` 판정 쓰는 예외 규칙이다
  7. `기본 거부` 이면 `전이 대상 있음` 무효다
  8. `입주로` 이면 `기본 거부` 무효다
  9. `만료로` 이면 `기본 거부` 무효다
  10. `입주 중 해지` 이면 `기본 거부` 무효다
  11. `입주 전 해지` 이면 `기본 거부` 무효다

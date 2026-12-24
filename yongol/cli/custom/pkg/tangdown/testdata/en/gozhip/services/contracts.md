# Contracts — permission and state transitions

Ported from the `contract` rule of gozhip `specs/admin/policy/authz.rego` (admin only) and the `states/contracts.md` diagram.
The operation that changes the status (`UpdateContractStatus`) takes the target status from the request, so each transition also checks its target:
the current state (`state`.`IsCurrentState`) is the warrant, and a requested target other than the transition's (`expression`.`NotEquals`) is an exception.
The role check is tangstd `policy`.`IsInRole`.

## tangdown:Subject
- this document is `contracts` of `services`

## tangdown:See
- see `policy` from `tangstd/policy`
- see `state` from `tangstd/state`
- see `expression` from `tangstd/expression`

## tangdown:Rules
- `전이 대상 있음` uses `expression`.`IsNotEmpty` with {value: ctx["contracts"]}
- `기본 거부` uses `expression`.`IsTrue` with {value: true}
- `관리자` uses `policy`.`IsInRole` with {user: ctx["current-claim"], user-role: ctx["current-claim"]["role"], role: "admin"}
- `계약됨` uses `state`.`IsCurrentState` with {from: "contracted", current-state: ctx["contracts"]["status"]}
- `입주` uses `state`.`IsCurrentState` with {from: "occupied", current-state: ctx["contracts"]["status"]}
- `입주 요청 아님` uses `expression`.`NotEquals` with {value: ctx["request"]["status"], target: "occupied"}
- `만료 요청 아님` uses `expression`.`NotEquals` with {value: ctx["request"]["status"], target: "expired"}
- `해지 요청 아님` uses `expression`.`NotEquals` with {value: ctx["request"]["status"], target: "terminated"}

## tangdown:Cases
- in case of `계약 관리 권한`
  1. `관리자` is a general rule
- in case of `contracted → occupied`
  1. `계약됨` is a general rule
  2. `입주 요청 아님` is an except rule
  3. don't `계약됨` when `입주 요청 아님`
- in case of `occupied → expired`
  1. `입주` is a general rule
  2. `만료 요청 아님` is an except rule
  3. don't `입주` when `만료 요청 아님`
- in case of `occupied → terminated`
  1. `입주` is a general rule
  2. `해지 요청 아님` is an except rule
  3. don't `입주` when `해지 요청 아님`
- in case of `contracted → terminated`
  1. `계약됨` is a general rule
  2. `해지 요청 아님` is an except rule
  3. don't `계약됨` when `해지 요청 아님`
- in case of `계약 전이 가능`
  1. `전이 대상 있음` is a general rule
  2. `기본 거부` is an except rule
  3. `입주로` is an except rule checking `contracted → occupied`
  4. `만료로` is an except rule checking `occupied → expired`
  5. `입주 중 해지` is an except rule checking `occupied → terminated`
  6. `입주 전 해지` is an except rule checking `contracted → terminated`
  7. don't `전이 대상 있음` when `기본 거부`
  8. don't `기본 거부` when `입주로`
  9. don't `기본 거부` when `만료로`
  10. don't `기본 거부` when `입주 중 해지`
  11. don't `기본 거부` when `입주 전 해지`

# Workflows — permission and state transitions

Ported from the `workflow` resource rules of legacy `policy/authz.rego` and the `states/workflows.md` diagram.
The operation document looks the row up into `ctx["workflows"]` first.
Role and organization checks are tangstd `policy` (`IsInRole`, `IsOwner`) rules, state checks `state` (`IsCurrentState`).
"Admin and same organization" is combined by the case: `관리자` is the warrant and `다른 조직` the exception.

## tangdown:Subject
- this document is `workflows` of `services`

## tangdown:See
- see `policy` from `tangstd/policy`
- see `state` from `tangstd/state`
- see `expression` from `tangstd/expression`

## tangdown:Rules
- `전이 대상 있음` uses `expression`.`IsNotEmpty` with {value: ctx["workflows"]}
- `기본 거부` uses `expression`.`IsTrue` with {value: true}
- `관리자` uses `policy`.`IsInRole` with {user: ctx["current-claim"], user-role: ctx["current-claim"]["role"], role: "admin"}
- `같은 조직` uses `policy`.`IsOwner` with {user: ctx["current-claim"], user-id: ctx["current-claim"]["org-id"], resource-owner: ctx["workflows"]["org-id"]}
- `다른 조직` uses `expression`.`NotEquals` with {value: ctx["workflows"]["org-id"], target: ctx["current-claim"]["org-id"]}
- `초안` uses `state`.`IsCurrentState` with {from: "draft", current-state: ctx["workflows"]["status"]}
- `활성` uses `state`.`IsCurrentState` with {from: "active", current-state: ctx["workflows"]["status"]}
- `일시정지` uses `state`.`IsCurrentState` with {from: "paused", current-state: ctx["workflows"]["status"]}

## tangdown:Cases
- in case of `생성 권한`
  1. `관리자` is a general rule
- in case of `실행 권한`
  1. `workflows` is required
  2. `같은 조직` is a general rule
- in case of `활성화 권한`
  1. `workflows` is required
  2. `관리자` is a general rule
  3. `다른 조직` is an except rule
  4. don't `관리자` when `다른 조직`
- in case of `draft → active`
  1. `초안` is a general rule
- in case of `paused → active`
  1. `일시정지` is a general rule
- in case of `active → paused`
  1. `활성` is a general rule
- in case of `active → active`
  1. `활성` is a general rule
- in case of `active → archived`
  1. `활성` is a general rule
- in case of `워크플로 전이 가능`
  1. `전이 대상 있음` is a general rule
  2. `기본 거부` is an except rule
  3. `초안에서` is an except rule checking `draft → active`
  4. `일시정지에서` is an except rule checking `paused → active`
  5. don't `전이 대상 있음` when `기본 거부`
  6. don't `기본 거부` when `초안에서`
  7. don't `기본 거부` when `일시정지에서`

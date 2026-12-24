# Activate a workflow

Legacy `service/workflow/ActivateWorkflow.ssac`: lookup (404) → permission (403) → organization lookup (404) → balance (402) → state transition (409) → status update.
This operation uses the transitions `draft → active` and `paused → active` (legacy diagram label `ActivateWorkflow`).
Permission uses the resource case directly as a do condition (`워크플로`.`활성화 권한`). The state check, where either transition will do, is a gate case.

## tangdown:Subject
- this document is `ActivateWorkflow` of `workflow`

## tangdown:See
- see `모델` from `yongol/model`
- see `과금` from `internal/billing`
- see `error` from `tangstd/errors`
- see `response` from `tangstd/response`
- see `expression` from `tangstd/expression`
- see `워크플로` from `..`

## tangdown:Rules
- `워크플로 있음` uses `expression`.`IsNotEmpty` with {value: ctx["workflows"]}
- `조직 있음` uses `expression`.`IsNotEmpty` with {value: ctx["organizations"]}
- `잔액 없음` uses `과금`.`IsZeroBalance` grounded on `organizations`

## tangdown:Cases
- in case of `워크플로 확인`
  1. `워크플로 있음` is a general rule
- in case of `조직 확인`
  1. `조직 있음` is a general rule
- in case of `잔액 확인`
  1. `조직 있음` is a general rule
  2. `잔액 없음` is a counter rule
  3. don't `조직 있음` when `잔액 없음`
- in case of `상태 확인`
  1. `전이 확인` is a general rule checking `워크플로`.`워크플로 전이 가능`

## tangdown:Provides
- provides `ActivateWorkflow`
  1. do `모델`.`WorkflowFindByID` with {id: ctx["request"]["id"]} into {result: ctx["workflows"]}
  2. do `error`.`Response` with {code: 404, message: "Workflow not found"} unless `워크플로 확인`
  3. do `error`.`Response` with {code: 403, message: "Forbidden"} unless `워크플로`.`활성화 권한`
  4. do `모델`.`OrganizationFindByID` with {id: ctx["workflows"]["org-id"]} into {result: ctx["organizations"]}
  5. do `error`.`Response` with {code: 404, message: "Organization not found"} unless `조직 확인`
  6. do `error`.`Response` with {code: 402, message: "Insufficient credits"} unless `잔액 확인`
  7. do `error`.`Response` with {code: 409, message: "Cannot transition to active"} unless `상태 확인`
  8. do `모델`.`WorkflowUpdateStatus` with {id: ctx["workflows"]["id"], status: "active"} into {result: ctx["workflows"]}
  9. do `response`.`JSON` with {workflow: ctx["workflows"]}

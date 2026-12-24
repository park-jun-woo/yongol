# Execute a workflow

Legacy `service/workflow/ExecuteWorkflow.ssac`: lookup (404) → permission (403) → state (409, `active → active`) → organization lookup (404) → balance (402)
→ external action → credit deduction → execution log → publish `workflow.executed`.
Compensation of the external action (`undo`) is decision pending in tangdown and is not written.
Permission and state use the resource cases directly as do conditions (`워크플로`.`실행 권한`, `워크플로`.`active → active`).

## tangdown:Subject
- this document is `ExecuteWorkflow` of `workflow`

## tangdown:See
- see `모델` from `yongol/model`
- see `큐` from `tangstd/queue`
- see `과금` from `internal/billing`
- see `작업자` from `internal/worker`
- see `error` from `tangstd/errors`
- see `expression` from `tangstd/expression`
- see `워크플로` from `..`

## tangdown:Rules
- `실행할 워크플로 있음` uses `expression`.`IsNotEmpty` with {value: ctx["workflows"]}
- `실행 조직 있음` uses `expression`.`IsNotEmpty` with {value: ctx["organizations"]}
- `실행 잔액 없음` uses `과금`.`IsZeroBalance` grounded on `organizations`

## tangdown:Cases
- in case of `실행 워크플로 확인`
  1. `실행할 워크플로 있음` is a general rule
- in case of `실행 조직 확인`
  1. `실행 조직 있음` is a general rule
- in case of `실행 잔액 확인`
  1. `실행 조직 있음` is a general rule
  2. `실행 잔액 없음` is a counter rule
  3. don't `실행 조직 있음` when `실행 잔액 없음`

## tangdown:Provides
- provides `ExecuteWorkflow`
  1. do `모델`.`WorkflowFindByID` with {id: ctx["request"]["id"]} into {result: ctx["workflows"]}
  2. do `error`.`Response` with {code: 404, message: "Workflow not found"} unless `실행 워크플로 확인`
  3. do `error`.`Response` with {code: 403, message: "Forbidden"} unless `워크플로`.`실행 권한`
  4. do `error`.`Response` with {code: 409, message: "Workflow is not active"} unless `워크플로`.`active → active`
  5. do `모델`.`OrganizationFindByID` with {id: ctx["workflows"]["org-id"]} into {result: ctx["organizations"]}
  6. do `error`.`Response` with {code: 404, message: "Organization not found"} unless `실행 조직 확인`
  7. do `error`.`Response` with {code: 402, message: "Insufficient credits"} unless `실행 잔액 확인`
  8. do `작업자`.`ProcessAction` once with {action-type: ctx["workflows"]["trigger-event"], config: ""}
  9. do `모델`.`OrganizationDeductCredits` with {id: ctx["organizations"]["id"], amount: 1}
  10. do `모델`.`ExecutionLogCreate` with {workflow-id: ctx["workflows"]["id"], org-id: ctx["workflows"]["org-id"], status: "completed", credits-spent: 1}
  11. do `큐`.`Publish` with {topic: "workflow.executed", payload: {workflow-id: ctx["workflows"]["id"], org-id: ctx["workflows"]["org-id"], status: "completed"}}

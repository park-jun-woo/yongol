# 워크플로 실행

레거시 `service/workflow/ExecuteWorkflow.ssac`: 조회(404) → 권한(403) → 상태(409, `active → active`) → 조직 조회(404) → 잔액(402)
→ 외부 작업 실행 → 크레딧 차감 → 실행 기록 → `workflow.executed` 발행.
외부 작업의 보상(`되돌린다`)은 tangdown에서 결정 대기라 쓰지 않는다.
권한과 상태는 자원 사안을 do 조건에서 바로 쓴다(`워크플로`.`실행 권한`, `워크플로`.`active → active`).

## tangdown:주제
- 이 문서는 `workflow` 의 `ExecuteWorkflow` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `큐` 는 `tangstd/queue` 에서 참조한다
- `과금` 은 `internal/billing` 에서 참조한다
- `작업자` 는 `internal/worker` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다
- `워크플로` 는 `..` 에서 참조한다

## tangdown:규칙
- `실행할 워크플로 있음` 은 {value: 맥락["workflows"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `실행 조직 있음` 은 {value: 맥락["organizations"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `실행 잔액 없음` 은 `organizations` 를 근거로 하는 `과금`.`IsZeroBalance` 쓰는 규칙이다

## tangdown:사안
- `실행 워크플로 확인` 의 경우에
  1. `실행할 워크플로 있음` 은 일반 규칙이다
- `실행 조직 확인` 의 경우에
  1. `실행 조직 있음` 은 일반 규칙이다
- `실행 잔액 확인` 의 경우에
  1. `실행 조직 있음` 은 일반 규칙이다
  2. `실행 잔액 없음` 은 반박 규칙이다
  3. `실행 잔액 없음` 이면 `실행 조직 있음` 무효다

## tangdown:업무
- `ExecuteWorkflow` 를 한다면
  1. {id: 맥락["request"]["id"]} 로 `모델`.`WorkflowFindByID` 해서 {result: 맥락["workflows"]} 에 쓴다
  2. `실행 워크플로 확인` 이 아니면 {code: 404, message: "Workflow not found"} 로 `error`.`Response` 한다
  3. `워크플로`.`실행 권한` 이 아니면 {code: 403, message: "Forbidden"} 로 `error`.`Response` 한다
  4. `워크플로`.`active → active` 이 아니면 {code: 409, message: "Workflow is not active"} 로 `error`.`Response` 한다
  5. {id: 맥락["workflows"]["org-id"]} 로 `모델`.`OrganizationFindByID` 해서 {result: 맥락["organizations"]} 에 쓴다
  6. `실행 조직 확인` 이 아니면 {code: 404, message: "Organization not found"} 로 `error`.`Response` 한다
  7. `실행 잔액 확인` 이 아니면 {code: 402, message: "Insufficient credits"} 로 `error`.`Response` 한다
  8. 한 번만 {action-type: 맥락["workflows"]["trigger-event"], config: ""} 로 `작업자`.`ProcessAction` 한다
  9. {id: 맥락["organizations"]["id"], amount: 1} 로 `모델`.`OrganizationDeductCredits` 한다
  10. {workflow-id: 맥락["workflows"]["id"], org-id: 맥락["workflows"]["org-id"], status: "completed", credits-spent: 1} 로 `모델`.`ExecutionLogCreate` 한다
  11. {topic: "workflow.executed", payload: {workflow-id: 맥락["workflows"]["id"], org-id: 맥락["workflows"]["org-id"], status: "completed"}} 로 `큐`.`Publish` 한다

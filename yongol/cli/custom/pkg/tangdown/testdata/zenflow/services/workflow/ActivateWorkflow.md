# 워크플로 활성화

레거시 `service/workflow/ActivateWorkflow.ssac`: 조회(404) → 권한(403) → 조직 조회(404) → 잔액(402) → 상태 전이(409) → 상태 바꾸기.
전이 `draft → active`, `paused → active`를 이 operation이 쓴다(레거시 상태도 라벨 `ActivateWorkflow`).
권한은 자원 사안을 do 조건에서 바로 쓴다(`워크플로`.`활성화 권한`). 전이 둘 중 하나면 되는 상태 확인은 관문 사안이 묶는다.

## tangdown:주제
- 이 문서는 `workflow` 의 `ActivateWorkflow` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `과금` 은 `internal/billing` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `response` 는 `tangstd/response` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다
- `워크플로` 는 `..` 에서 참조한다

## tangdown:규칙
- `워크플로 있음` 은 {value: 맥락["workflows"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `조직 있음` 은 {value: 맥락["organizations"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다
- `잔액 없음` 은 `organizations` 를 근거로 하는 `과금`.`IsZeroBalance` 쓰는 규칙이다

## tangdown:사안
- `워크플로 확인` 의 경우에
  1. `워크플로 있음` 은 일반 규칙이다
- `조직 확인` 의 경우에
  1. `조직 있음` 은 일반 규칙이다
- `잔액 확인` 의 경우에
  1. `조직 있음` 은 일반 규칙이다
  2. `잔액 없음` 은 반박 규칙이다
  3. `잔액 없음` 이면 `조직 있음` 무효다
- `상태 확인` 의 경우에
  1. `전이 확인` 은 `워크플로`.`워크플로 전이 가능` 판정 쓰는 일반 규칙이다

## tangdown:업무
- `ActivateWorkflow` 를 한다면
  1. {id: 맥락["request"]["id"]} 로 `모델`.`WorkflowFindByID` 해서 {result: 맥락["workflows"]} 에 쓴다
  2. `워크플로 확인` 이 아니면 {code: 404, message: "Workflow not found"} 로 `error`.`Response` 한다
  3. `워크플로`.`활성화 권한` 이 아니면 {code: 403, message: "Forbidden"} 로 `error`.`Response` 한다
  4. {id: 맥락["workflows"]["org-id"]} 로 `모델`.`OrganizationFindByID` 해서 {result: 맥락["organizations"]} 에 쓴다
  5. `조직 확인` 이 아니면 {code: 404, message: "Organization not found"} 로 `error`.`Response` 한다
  6. `잔액 확인` 이 아니면 {code: 402, message: "Insufficient credits"} 로 `error`.`Response` 한다
  7. `상태 확인` 이 아니면 {code: 409, message: "Cannot transition to active"} 로 `error`.`Response` 한다
  8. {id: 맥락["workflows"]["id"], status: "active"} 로 `모델`.`WorkflowUpdateStatus` 해서 {result: 맥락["workflows"]} 에 쓴다
  9. {workflow: 맥락["workflows"]} 로 `response`.`JSON` 한다

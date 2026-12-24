# 워크플로 만들기

레거시 `service/workflow/CreateWorkflow.ssac`. 관리자만(`워크플로`.`생성 권한`). 그 사안을 do 조건에서 바로 써서 이 문서에는 사안이 없다.

## tangdown:주제
- 이 문서는 `workflow` 의 `CreateWorkflow` 이다

## tangdown:참조
- `모델` 은 `yongol/model` 에서 참조한다
- `error` 는 `tangstd/errors` 에서 참조한다
- `워크플로` 는 `..` 에서 참조한다

## tangdown:업무
- `CreateWorkflow` 를 한다면
  1. `워크플로`.`생성 권한` 이 아니면 {code: 403, message: "Forbidden"} 로 `error`.`Response` 한다
  2. {org-id: 맥락["current-claim"]["org-id"], title: 맥락["request"]["title"], trigger-event: 맥락["request"]["trigger-event"]} 로 `모델`.`WorkflowCreate` 해서 {result: 맥락["workflows"]} 에 쓴다

# 워크플로 실행 후 웹훅 전달

레거시 `service/webhook/OnWorkflowExecuted.ssac`(`@subscribe "workflow.executed"` + `@call webhookdelivery.Deliver`). 구독 처리기 문서: features `topics`의 handle이 업무 이름이고, 입력은 `message` 하나다.

## tangdown:주제
- 이 문서는 `webhook` 의 `OnWorkflowExecuted` 이다

## tangdown:참조
- `웹훅` 은 `internal/webhookdelivery` 에서 참조한다
- `expression` 은 `tangstd/expression` 에서 참조한다

## tangdown:규칙
- `상태 있음` 은 {value: 맥락["message"]["status"]} 을 기준으로 하는 `expression`.`IsNotEmpty` 쓰는 규칙이다

## tangdown:사안
- `전달 가능` 의 경우에
  1. `상태 있음` 은 일반 규칙이다

## tangdown:업무
- `OnWorkflowExecuted` 를 한다면
  1. `전달 가능` 이면 한 번만 {url: "simulated", payload: 맥락["message"]["status"]} 로 `웹훅`.`Deliver` 한다

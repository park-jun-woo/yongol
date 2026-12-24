# Deliver the webhook after a workflow runs

Legacy `service/webhook/OnWorkflowExecuted.ssac` (`@subscribe "workflow.executed"` + `@call webhookdelivery.Deliver`). Handler document: the handle of the features `topics` entry is the endpoint name, and its only input is `message`.

## tangdown:Subject
- this document is `OnWorkflowExecuted` of `webhook`

## tangdown:See
- see `웹훅` from `internal/webhookdelivery`
- see `expression` from `tangstd/expression`

## tangdown:Rules
- `상태 있음` uses `expression`.`IsNotEmpty` with {value: ctx["message"]["status"]}

## tangdown:Cases
- in case of `전달 가능`
  1. `상태 있음` is a general rule

## tangdown:Provides
- provides `OnWorkflowExecuted`
  1. do `웹훅`.`Deliver` once with {url: "simulated", payload: ctx["message"]["status"]} when `전달 가능`

# STOAV-021

data-action calls a non-GET OpenAPI operation and names no data-redirect page

## tango:Subject

- this document is `STOAV021` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV021 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV021 operation found is false` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}
- `STOAV021 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV021 redirect is true` uses `expression`.`IsTrue` with {value: ctx["redirect"]}
- `STOAV021 success handler is true` uses `expression`.`IsTrue` with {value: ctx["successHandler"]}

## tango:Cases

- in case of `STOAV-021`
  1. `STOAV021 attribute equals data-action` is a general rule
  2. `STOAV021 operation found is false` is an except rule
  3. `STOAV021 method equals GET` is an except rule
  4. `STOAV021 redirect is true` is an except rule
  5. `STOAV021 success handler is true` is an except rule
  6. don't `STOAV021 attribute equals data-action` when `STOAV021 operation found is false`
  7. don't `STOAV021 attribute equals data-action` when `STOAV021 method equals GET`
  8. don't `STOAV021 attribute equals data-action` when `STOAV021 redirect is true`
  9. don't `STOAV021 attribute equals data-action` when `STOAV021 success handler is true`

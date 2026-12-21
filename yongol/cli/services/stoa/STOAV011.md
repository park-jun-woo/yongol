# STOAV-011

data-fetch names an OpenAPI operation that is not GET

## tango:Subject

- this document is `STOAV011` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV011 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}
- `STOAV011 attribute differs from data-fetch` uses `expression`.`NotEquals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV011 operation found is false` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}

## tango:Cases

- in case of `STOAV-011`
  1. `STOAV011 method differs from GET` is a general rule
  2. `STOAV011 attribute differs from data-fetch` is an except rule
  3. `STOAV011 operation found is false` is an except rule
  4. don't `STOAV011 method differs from GET` when `STOAV011 attribute differs from data-fetch`
  5. don't `STOAV011 method differs from GET` when `STOAV011 operation found is false`

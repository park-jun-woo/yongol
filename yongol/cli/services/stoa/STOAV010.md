# STOAV-010

data-fetch, data-action or data-logout names an operationId that the OpenAPI document of its app does not have

## tango:Subject

- this document is `STOAV010` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV010 operation not found` uses `expression`.`IsNotTrue` with {value: ctx["operationFound"]}

## tango:Cases

- in case of `STOAV-010`
  1. `STOAV010 operation not found` is a general rule

# FTMFV-001

backend.rate_limit key is not the op of any features catalog, so the generated backend limits nothing for it

## tango:Subject

- this document is `FTMFV001` of `ftmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTMFV001 operation absent from catalog` uses `expression`.`IsNotIn` with {value: ctx["rateLimitKey"], list: ctx["operationIDs"]}

## tango:Cases

- in case of `FTMFV-001`
  1. `FTMFV001 operation absent from catalog` is a general rule

# STOAV-017

data-out of a fetch or action names a result that the 2xx response body of its OpenAPI operation does not have

## tango:Subject

- this document is `STOAV017` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV017 output reported is true` uses `expression`.`IsTrue` with {value: ctx["outputReported"]}
- `STOAV017 body found is true` uses `expression`.`IsTrue` with {value: ctx["bodyFound"]}
- `STOAV017 response property equals missing` uses `expression`.`IsTrue` with {value: ctx["responsePropertyMissing"]}
- `STOAV017 output name is empty` uses `expression`.`IsEmpty` with {value: ctx["outputName"]}
- `STOAV017 body found is false` uses `expression`.`IsNotTrue` with {value: ctx["bodyFound"]}
- `STOAV017 attribute absent from data-fetch,data-action` uses `expression`.`IsNotIn` with {value: ctx["attribute"], list: "data-fetch,data-action"}
- `STOAV017 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV017 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV017 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV017 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}

## tango:Cases

- in case of `STOAV-017`
  1. `STOAV017 output reported is true` is a general rule
  2. `STOAV017 body found is true` is an except rule
  3. `STOAV017 response property equals missing` is an except rule
  4. `STOAV017 output name is empty` is an except rule
  5. `STOAV017 body found is false` is an except rule
  6. `STOAV017 attribute absent from data-fetch,data-action` is an except rule
  7. `STOAV017 attribute equals data-fetch` is an except rule
  8. `STOAV017 method equals GET` is an except rule
  9. `STOAV017 attribute equals data-action` is an except rule
  10. `STOAV017 method differs from GET` is an except rule
  11. don't `STOAV017 output reported is true` when `STOAV017 body found is true`
  12. don't `STOAV017 body found is true` when `STOAV017 response property equals missing`
  13. don't `STOAV017 output reported is true` when `STOAV017 output name is empty`
  14. don't `STOAV017 output name is empty` when `STOAV017 body found is false`
  15. don't `STOAV017 output reported is true` when `STOAV017 attribute absent from data-fetch,data-action`
  16. don't `STOAV017 output reported is true` when `STOAV017 attribute equals data-fetch`
  17. don't `STOAV017 attribute equals data-fetch` when `STOAV017 method equals GET`
  18. don't `STOAV017 output reported is true` when `STOAV017 attribute equals data-action`
  19. don't `STOAV017 attribute equals data-action` when `STOAV017 method differs from GET`

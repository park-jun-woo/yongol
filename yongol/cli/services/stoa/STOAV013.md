# STOAV-013

data-in of a fetch or action names no argument of its OpenAPI operation (a path or query parameter, or a top-level request body field of an action)

## tango:Subject

- this document is `STOAV013` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV013 not a parameter` uses `expression`.`IsNotTrue` with {value: ctx["parameterFound"]}
- `STOAV013 attribute differs from data-fetch` uses `expression`.`NotEquals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV013 body found is false` uses `expression`.`IsNotTrue` with {value: ctx["bodyFound"]}
- `STOAV013 property equals missing` uses `expression`.`IsTrue` with {value: ctx["propertyMissing"]}
- `STOAV013 attribute absent from data-fetch,data-action` uses `expression`.`IsNotIn` with {value: ctx["attribute"], list: "data-fetch,data-action"}
- `STOAV013 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV013 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV013 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV013 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}

## tango:Cases

- in case of `STOAV-013`
  1. `STOAV013 not a parameter` is a general rule
  2. `STOAV013 attribute differs from data-fetch` is an except rule
  3. `STOAV013 body found is false` is an except rule
  4. `STOAV013 property equals missing` is an except rule
  5. `STOAV013 attribute absent from data-fetch,data-action` is an except rule
  6. `STOAV013 attribute equals data-fetch` is an except rule
  7. `STOAV013 method equals GET` is an except rule
  8. `STOAV013 attribute equals data-action` is an except rule
  9. `STOAV013 method differs from GET` is an except rule
  10. don't `STOAV013 not a parameter` when `STOAV013 attribute differs from data-fetch`
  11. don't `STOAV013 attribute differs from data-fetch` when `STOAV013 body found is false`
  12. don't `STOAV013 attribute differs from data-fetch` when `STOAV013 property equals missing`
  13. don't `STOAV013 not a parameter` when `STOAV013 attribute absent from data-fetch,data-action`
  14. don't `STOAV013 not a parameter` when `STOAV013 attribute equals data-fetch`
  15. don't `STOAV013 attribute equals data-fetch` when `STOAV013 method equals GET`
  16. don't `STOAV013 not a parameter` when `STOAV013 attribute equals data-action`
  17. don't `STOAV013 attribute equals data-action` when `STOAV013 method differs from GET`

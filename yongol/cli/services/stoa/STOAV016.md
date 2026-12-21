# STOAV-016

bare data-in of an action sends an event field that the request body of its OpenAPI operation does not have

## tango:Subject

- this document is `STOAV016` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV016 body property equals missing` uses `expression`.`IsTrue` with {value: ctx["bodyPropertyMissing"]}
- `STOAV016 body found is false` uses `expression`.`IsNotTrue` with {value: ctx["bodyFound"]}
- `STOAV016 event found is false` uses `expression`.`IsNotTrue` with {value: ctx["eventFound"]}
- `STOAV016 attribute absent from data-fetch,data-action` uses `expression`.`IsNotIn` with {value: ctx["attribute"], list: "data-fetch,data-action"}
- `STOAV016 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV016 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV016 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV016 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}

## tango:Cases

- in case of `STOAV-016`
  1. `STOAV016 body property equals missing` is a general rule
  2. `STOAV016 body found is false` is an except rule
  3. `STOAV016 event found is false` is an except rule
  4. `STOAV016 attribute absent from data-fetch,data-action` is an except rule
  5. `STOAV016 attribute equals data-fetch` is an except rule
  6. `STOAV016 method equals GET` is an except rule
  7. `STOAV016 attribute equals data-action` is an except rule
  8. `STOAV016 method differs from GET` is an except rule
  9. don't `STOAV016 body property equals missing` when `STOAV016 body found is false`
  10. don't `STOAV016 body property equals missing` when `STOAV016 event found is false`
  11. don't `STOAV016 body property equals missing` when `STOAV016 attribute absent from data-fetch,data-action`
  12. don't `STOAV016 body property equals missing` when `STOAV016 attribute equals data-fetch`
  13. don't `STOAV016 attribute equals data-fetch` when `STOAV016 method equals GET`
  14. don't `STOAV016 body property equals missing` when `STOAV016 attribute equals data-action`
  15. don't `STOAV016 attribute equals data-action` when `STOAV016 method differs from GET`

# STOAV-018

value type of a data-in entry of a fetch or action does not fit the type of the OpenAPI parameter or request body field it fills

## tango:Subject

- this document is `STOAV018` of `stoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STOAV018 source kind absent from target kinds` uses `expression`.`IsNotIn` with {value: ctx["sourceKind"], list: ctx["targetKinds"]}
- `STOAV018 source known is false` uses `expression`.`IsNotTrue` with {value: ctx["sourceKnown"]}
- `STOAV018 target known is false` uses `expression`.`IsNotTrue` with {value: ctx["targetKnown"]}
- `STOAV018 source kind equals null` uses `expression`.`Equals` with {value: ctx["sourceKind"], target: "null"}
- `STOAV018 nullable is false` uses `expression`.`IsNotTrue` with {value: ctx["nullable"]}
- `STOAV018 source kind equals integer` uses `expression`.`Equals` with {value: ctx["sourceKind"], target: "integer"}
- `STOAV018 number allowed is false` uses `expression`.`IsNotTrue` with {value: ctx["numberAllowed"]}
- `STOAV018 url text is true` uses `expression`.`IsTrue` with {value: ctx["urlText"]}
- `STOAV018 source kind differs from string` uses `expression`.`NotEquals` with {value: ctx["sourceKind"], target: "string"}
- `STOAV018 parameter is false` uses `expression`.`IsNotTrue` with {value: ctx["parameter"]}
- `STOAV018 scalar allowed is false` uses `expression`.`IsNotTrue` with {value: ctx["scalarAllowed"]}
- `STOAV018 attribute absent from data-fetch,data-action` uses `expression`.`IsNotIn` with {value: ctx["attribute"], list: "data-fetch,data-action"}
- `STOAV018 attribute equals data-fetch` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-fetch"}
- `STOAV018 method equals GET` uses `expression`.`Equals` with {value: ctx["method"], target: "GET"}
- `STOAV018 attribute equals data-action` uses `expression`.`Equals` with {value: ctx["attribute"], target: "data-action"}
- `STOAV018 method differs from GET` uses `expression`.`NotEquals` with {value: ctx["method"], target: "GET"}

## tango:Cases

- in case of `STOAV-018`
  1. `STOAV018 source kind absent from target kinds` is a general rule
  2. `STOAV018 source known is false` is an except rule
  3. `STOAV018 target known is false` is an except rule
  4. `STOAV018 source kind equals null` is an except rule
  5. `STOAV018 nullable is false` is an except rule
  6. `STOAV018 source kind equals integer` is an except rule
  7. `STOAV018 number allowed is false` is an except rule
  8. `STOAV018 url text is true` is an except rule
  9. `STOAV018 source kind differs from string` is an except rule
  10. `STOAV018 parameter is false` is an except rule
  11. `STOAV018 scalar allowed is false` is an except rule
  12. `STOAV018 attribute absent from data-fetch,data-action` is an except rule
  13. `STOAV018 attribute equals data-fetch` is an except rule
  14. `STOAV018 method equals GET` is an except rule
  15. `STOAV018 attribute equals data-action` is an except rule
  16. `STOAV018 method differs from GET` is an except rule
  17. don't `STOAV018 source kind absent from target kinds` when `STOAV018 source known is false`
  18. don't `STOAV018 source kind absent from target kinds` when `STOAV018 target known is false`
  19. don't `STOAV018 source kind absent from target kinds` when `STOAV018 source kind equals null`
  20. don't `STOAV018 source kind equals null` when `STOAV018 nullable is false`
  21. don't `STOAV018 source kind absent from target kinds` when `STOAV018 source kind equals integer`
  22. don't `STOAV018 source kind equals integer` when `STOAV018 number allowed is false`
  23. don't `STOAV018 source kind absent from target kinds` when `STOAV018 url text is true`
  24. don't `STOAV018 url text is true` when `STOAV018 source kind differs from string`
  25. don't `STOAV018 url text is true` when `STOAV018 parameter is false`
  26. don't `STOAV018 url text is true` when `STOAV018 scalar allowed is false`
  27. don't `STOAV018 source kind absent from target kinds` when `STOAV018 attribute absent from data-fetch,data-action`
  28. don't `STOAV018 source kind absent from target kinds` when `STOAV018 attribute equals data-fetch`
  29. don't `STOAV018 attribute equals data-fetch` when `STOAV018 method equals GET`
  30. don't `STOAV018 source kind absent from target kinds` when `STOAV018 attribute equals data-action`
  31. don't `STOAV018 attribute equals data-action` when `STOAV018 method differs from GET`

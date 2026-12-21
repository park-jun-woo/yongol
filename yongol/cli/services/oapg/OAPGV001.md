# OAPGV-001

OpenAPI schema property's type/format does not match the DDL column it names (TIMESTAMPTZ string/date-time, DATE string/date, UUID string/uuid, BIGINT integer/int64, ...)

## tango:Subject

- this document is `OAPGV001` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-001 mapped column` uses `expression`.`IsTrue` with {value: ctx["mapped"]}
- `OAPGV-001 unknown property type` uses `expression`.`IsEmpty` with {value: ctx["actual"]}
- `OAPGV-001 matching type` uses `expression`.`Equals` with {value: ctx["actual"], target: ctx["expected"]}
- `OAPGV-001 wrong format` uses `expression`.`NotEquals` with {value: ctx["format"], target: ctx["requiredFormat"]}
- `OAPGV-001 unconstrained format` uses `expression`.`IsEmpty` with {value: ctx["requiredFormat"]}
- `OAPGV-001 date on text` uses `expression`.`IsIn` with {value: ctx["format"], list: "date,date-time"}
- `OAPGV-001 not text` uses `expression`.`IsNotTrue` with {value: ctx["text"]}
- `OAPGV-001 json on text` uses `expression`.`IsIn` with {value: ctx["actual"], list: "array,object"}

## tango:Cases

- in case of `OAPGV-001`
  1. `OAPGV-001 mapped column` is a general rule
  2. `OAPGV-001 unknown property type` is an except rule
  3. `OAPGV-001 matching type` is an except rule
  4. `OAPGV-001 wrong format` is an except rule
  5. `OAPGV-001 unconstrained format` is an except rule
  6. `OAPGV-001 date on text` is an except rule
  7. `OAPGV-001 not text` is an except rule
  8. `OAPGV-001 json on text` is an except rule
  9. don't `OAPGV-001 mapped column` when `OAPGV-001 unknown property type`
  10. don't `OAPGV-001 mapped column` when `OAPGV-001 matching type`
  11. don't `OAPGV-001 matching type` when `OAPGV-001 wrong format`
  12. don't `OAPGV-001 wrong format` when `OAPGV-001 unconstrained format`
  13. don't `OAPGV-001 matching type` when `OAPGV-001 date on text`
  14. don't `OAPGV-001 date on text` when `OAPGV-001 not text`
  15. don't `OAPGV-001 mapped column` when `OAPGV-001 json on text`
  16. don't `OAPGV-001 json on text` when `OAPGV-001 not text`
  17. don't `OAPGV-001 json on text` when `OAPGV-001 date on text`

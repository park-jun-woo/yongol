# OAPGV-004

string property of a VARCHAR(n)/CHAR(n) column declares no maxLength or one above n

## tango:Subject

- this document is `OAPGV004` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-004 string column` uses `expression`.`Equals` with {value: ctx["columnKind"], target: "string"}
- `OAPGV-004 unbounded` uses `expression`.`Equals` with {value: ctx["length"], target: 0}
- `OAPGV-004 array` uses `expression`.`IsGreaterThan` with {value: ctx["arrayDims"], target: 0}
- `OAPGV-004 other property` uses `expression`.`NotEquals` with {value: ctx["propertyType"], target: "string"}
- `OAPGV-004 within limit` uses `expression`.`IsAtMost` with {value: ctx["maxLength"], target: ctx["length"]}
- `OAPGV-004 limit omitted` uses `expression`.`IsNotTrue` with {value: ctx["specified"]}

## tango:Cases

- in case of `OAPGV-004`
  1. `OAPGV-004 string column` is a general rule
  2. `OAPGV-004 unbounded` is an except rule
  3. `OAPGV-004 array` is an except rule
  4. `OAPGV-004 other property` is an except rule
  5. `OAPGV-004 within limit` is an except rule
  6. `OAPGV-004 limit omitted` is an except rule
  7. don't `OAPGV-004 string column` when `OAPGV-004 unbounded`
  8. don't `OAPGV-004 string column` when `OAPGV-004 array`
  9. don't `OAPGV-004 string column` when `OAPGV-004 other property`
  10. don't `OAPGV-004 string column` when `OAPGV-004 within limit`
  11. don't `OAPGV-004 within limit` when `OAPGV-004 limit omitted`

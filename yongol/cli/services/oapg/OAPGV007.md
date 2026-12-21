# OAPGV-007

property declares an enum but its column has no CHECK (col IN (...))

## tango:Subject

- this document is `OAPGV007` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-007 enumCount above 0` uses `expression`.`IsGreaterThan` with {value: ctx["enumCount"], target: 0}
- `OAPGV-007 checkCount above 0` uses `expression`.`IsGreaterThan` with {value: ctx["checkCount"], target: 0}

## tango:Cases

- in case of `OAPGV-007`
  1. `OAPGV-007 enumCount above 0` is a general rule
  2. `OAPGV-007 checkCount above 0` is an except rule
  3. don't `OAPGV-007 enumCount above 0` when `OAPGV-007 checkCount above 0`

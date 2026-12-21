# PGMFV-004

role of the root roles is not allowed by the CHECK (col IN (...)) of the role claim's user_table column

## tango:Subject

- this document is `PGMFV004` of `pgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `PGMFV004 role not allowed` uses `expression`.`IsNotTrue` with {value: ctx["allowed"]}
- `PGMFV004 role claim is false` uses `expression`.`IsNotTrue` with {value: ctx["roleClaim"]}
- `PGMFV004 check found is false` uses `expression`.`IsNotTrue` with {value: ctx["checkFound"]}

## tango:Cases

- in case of `PGMFV-004`
  1. `PGMFV004 role not allowed` is a general rule
  2. `PGMFV004 role claim is false` is an except rule
  3. `PGMFV004 check found is false` is an except rule
  4. don't `PGMFV004 role not allowed` when `PGMFV004 role claim is false`
  5. don't `PGMFV004 role not allowed` when `PGMFV004 check found is false`

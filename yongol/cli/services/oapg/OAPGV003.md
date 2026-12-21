# OAPGV-003

property of a table-named OpenAPI schema is no column of that table

## tango:Subject

- this document is `OAPGV003` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-003 property outside columns` uses `expression`.`IsNotIn` with {value: ctx["property"], list: ctx["columns"]}

## tango:Cases

- in case of `OAPGV-003`
  1. `OAPGV-003 property outside columns` is a general rule

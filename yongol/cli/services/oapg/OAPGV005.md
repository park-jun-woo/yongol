# OAPGV-005

property of a CHECK (col IN (...)) column declares no enum, or an enum with other values

Compare canonical JSON arrays of sorted distinct values. Omitted enums use the empty string.

## tango:Subject

- this document is `OAPGV005` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-005 different sets` uses `expression`.`NotEquals` with {value: ctx["enum"], target: ctx["checks"]}

## tango:Cases

- in case of `OAPGV-005`
  1. `OAPGV-005 different sets` is a general rule

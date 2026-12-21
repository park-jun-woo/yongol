# OAPGL-001

success response returns an entity inline instead of a $ref to its schema

## tango:Subject

- this document is `OAPGL001` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGL-001 inline` uses `expression`.`IsTrue` with {value: ctx["inline"]}
- `OAPGL-001 shapeCount above 1` uses `expression`.`IsGreaterThan` with {value: ctx["shapeCount"], target: 1}

## tango:Cases

- in case of `OAPGL-001`
  1. `OAPGL-001 inline` is a general rule
  2. `OAPGL-001 shapeCount above 1` is an except rule
  3. don't `OAPGL-001 inline` when `OAPGL-001 shapeCount above 1`

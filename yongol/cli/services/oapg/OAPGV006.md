# OAPGV-006

one entity is returned by success responses in different shapes ($ref vs inline, or different inline keys)

## tango:Subject

- this document is `OAPGV006` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGV-006 shapeCount above 1` uses `expression`.`IsGreaterThan` with {value: ctx["shapeCount"], target: 1}

## tango:Cases

- in case of `OAPGV-006`
  1. `OAPGV-006 shapeCount above 1` is a general rule

# FTOAV-002

OpenAPI operation has no operationId, or one that is not an op of the features catalog

## tango:Subject

- this document is `FTOAV002` of `ftoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTOAV002 operation absent from catalog` uses `expression`.`IsNotIn` with {value: ctx["apiID"], list: ctx["namedFeatureIDs"]}

## tango:Cases

- in case of `FTOAV-002`
  1. `FTOAV002 operation absent from catalog` is a general rule

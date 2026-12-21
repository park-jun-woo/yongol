# OAPGL-002

column of a table is no property of the OpenAPI schema that names the table

## tango:Subject

- this document is `OAPGL002` of `oapg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OAPGL-002 column outside properties` uses `expression`.`IsNotIn` with {value: ctx["column"], list: ctx["properties"]}
- `OAPGL-002 sensitive` uses `expression`.`IsTrue` with {value: ctx["sensitive"]}
- `OAPGL-002 archived` uses `expression`.`IsTrue` with {value: ctx["archived"]}

## tango:Cases

- in case of `OAPGL-002`
  1. `OAPGL-002 column outside properties` is a general rule
  2. `OAPGL-002 sensitive` is an except rule
  3. `OAPGL-002 archived` is an except rule
  4. don't `OAPGL-002 column outside properties` when `OAPGL-002 sensitive`
  5. don't `OAPGL-002 column outside properties` when `OAPGL-002 archived`

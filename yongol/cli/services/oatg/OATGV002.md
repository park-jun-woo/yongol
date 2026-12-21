# OATGV-002

response do of an operation document writes a body key that is no property of the response schema it answers with

## tango:Subject

- this document is `OATGV002` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGV-002 key outside properties` uses `expression`.`IsNotIn` with {value: ctx["key"], list: ctx["properties"]}
- `OATGV-002 not closed` uses `expression`.`IsNotTrue` with {value: ctx["closed"]}

## tango:Cases

- in case of `OATGV-002`
  1. `OATGV-002 key outside properties` is a general rule
  2. `OATGV-002 not closed` is an except rule
  3. don't `OATGV-002 key outside properties` when `OATGV-002 not closed`

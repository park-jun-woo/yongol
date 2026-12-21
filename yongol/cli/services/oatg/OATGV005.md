# OATGV-005

response do of an operation document leaves out a property the response schema it answers with requires

## tango:Subject

- this document is `OATGV005` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGV-005 required outside keys` uses `expression`.`IsNotIn` with {value: ctx["required"], list: ctx["keys"]}
- `OATGV-005 opaque` uses `expression`.`IsTrue` with {value: ctx["opaque"]}

## tango:Cases

- in case of `OATGV-005`
  1. `OATGV-005 required outside keys` is a general rule
  2. `OATGV-005 opaque` is an except rule
  3. don't `OATGV-005 required outside keys` when `OATGV-005 opaque`

# OATGL-001

request input (parameter or request body property) an operation declares is read by no TANGO document of its operation

## tango:Subject

- this document is `OATGL001` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGL-001 name outside reads` uses `expression`.`IsNotIn` with {value: ctx["name"], list: ctx["reads"]}
- `OATGL-001 whole` uses `expression`.`IsTrue` with {value: ctx["whole"]}
- `OATGL-001 retired` uses `expression`.`IsTrue` with {value: ctx["retired"]}

## tango:Cases

- in case of `OATGL-001`
  1. `OATGL-001 name outside reads` is a general rule
  2. `OATGL-001 whole` is an except rule
  3. `OATGL-001 retired` is an except rule
  4. don't `OATGL-001 name outside reads` when `OATGL-001 whole`
  5. don't `OATGL-001 name outside reads` when `OATGL-001 retired`

# OATGV-004

rejection do (errors Response) of an operation document uses a code its operation does not declare, or declares without an application/json body schema

## tango:Subject

- this document is `OATGV004` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGV-004 rejection` uses `expression`.`IsTrue` with {value: true}
- `OATGV-004 json schema` uses `expression`.`IsTrue` with {value: ctx["hasJsonSchema"]}
- `OATGV-004 undeclared` uses `expression`.`IsNotTrue` with {value: ctx["declared"]}

## tango:Cases

- in case of `OATGV-004`
  1. `OATGV-004 rejection` is a general rule
  2. `OATGV-004 json schema` is an except rule
  3. `OATGV-004 undeclared` is an except rule
  4. don't `OATGV-004 rejection` when `OATGV-004 json schema`
  5. don't `OATGV-004 json schema` when `OATGV-004 undeclared`

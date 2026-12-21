# OATGV-003

response do of an operation document answers with a status its operation does not declare, or sends a JSON body where the declared response has none

## tango:Subject

- this document is `OATGV003` of `oatg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `OATGV-003 response call` uses `expression`.`IsTrue` with {value: true}
- `OATGV-003 status declared` uses `expression`.`IsTrue` with {value: ctx["declared"]}
- `OATGV-003 no success status` uses `expression`.`Equals` with {value: ctx["status"], target: 0}
- `OATGV-003 json absent` uses `expression`.`IsNotTrue` with {value: ctx["hasJson"]}
- `OATGV-003 no body` uses `expression`.`Equals` with {value: ctx["function"], target: "NoContent"}

## tango:Cases

- in case of `OATGV-003`
  1. `OATGV-003 response call` is a general rule
  2. `OATGV-003 status declared` is an except rule
  3. `OATGV-003 no success status` is an except rule
  4. `OATGV-003 json absent` is an except rule
  5. `OATGV-003 no body` is an except rule
  6. don't `OATGV-003 response call` when `OATGV-003 status declared`
  7. don't `OATGV-003 status declared` when `OATGV-003 no success status`
  8. don't `OATGV-003 status declared` when `OATGV-003 json absent`
  9. don't `OATGV-003 json absent` when `OATGV-003 no body`

# STMFL-002

frontend.auth.refresh_field is declared, but an app that saves the token never writes ctx["session"][refresh_field]

## tango:Subject

- this document is `STMFL002` of `stmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STMFL002 refresh field is present` uses `expression`.`IsNotEmpty` with {value: ctx["refreshField"]}
- `STMFL002 token written is false` uses `expression`.`IsNotTrue` with {value: ctx["tokenWritten"]}
- `STMFL002 refresh written is true` uses `expression`.`IsTrue` with {value: ctx["refreshWritten"]}

## tango:Cases

- in case of `STMFL-002`
  1. `STMFL002 refresh field is present` is a general rule
  2. `STMFL002 token written is false` is an except rule
  3. `STMFL002 refresh written is true` is an except rule
  4. don't `STMFL002 refresh field is present` when `STMFL002 token written is false`
  5. don't `STMFL002 refresh field is present` when `STMFL002 refresh written is true`

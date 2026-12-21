# STMFV-003

an action writes a ctx["session"] field that is neither frontend.auth.token_field nor refresh_field

## tango:Subject

- this document is `STMFV003` of `stmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `unknown session field` uses `expression`.`IsNotIn` with {value: ctx["sessionField"], list: ctx["declaredFields"]}

## tango:Cases

- in case of `STMFV-003`
  1. `unknown session field` is a general rule

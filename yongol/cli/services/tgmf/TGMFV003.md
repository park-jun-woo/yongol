# TGMFV-003

claims object of auth.IssueToken or auth.RefreshToken writes a key that backend.auth.claims does not declare

## tango:Subject

- this document is `TGMFV003` of `tgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMFV-003 key outside claims` uses `expression`.`IsNotIn` with {value: ctx["key"], list: ctx["claims"]}
- `TGMFV-003 not auth` uses `expression`.`IsNotTrue` with {value: ctx["auth"]}

## tango:Cases

- in case of `TGMFV-003`
  1. `TGMFV-003 key outside claims` is a general rule
  2. `TGMFV-003 not auth` is an except rule
  3. don't `TGMFV-003 key outside claims` when `TGMFV-003 not auth`

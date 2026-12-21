# STMFV-002

a data-roles value of the sitemap or a page root is not a role of manifest.yaml

## tango:Subject

- this document is `STMFV002` of `stmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STMFV002 role absent from roles` uses `expression`.`IsNotIn` with {value: ctx["role"], list: ctx["roles"]}
- `STMFV002 role is empty` uses `expression`.`IsEmpty` with {value: ctx["role"]}

## tango:Cases

- in case of `STMFV-002`
  1. `STMFV002 role absent from roles` is a general rule
  2. `STMFV002 role is empty` is an except rule
  3. don't `STMFV002 role absent from roles` when `STMFV002 role is empty`

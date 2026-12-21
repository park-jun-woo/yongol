# TGMFV-002

rule using policy.IsInRole names a role literal that is neither in the manifest roles nor a reserved role (guest, signed, admin)

## tango:Subject

- this document is `TGMFV002` of `tgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMFV-002 role outside roles` uses `expression`.`IsNotIn` with {value: ctx["role"], list: ctx["roles"]}
- `TGMFV-002 not role literal` uses `expression`.`IsNotTrue` with {value: ctx["literal"]}

## tango:Cases

- in case of `TGMFV-002`
  1. `TGMFV-002 role outside roles` is a general rule
  2. `TGMFV-002 not role literal` is an except rule
  3. don't `TGMFV-002 role outside roles` when `TGMFV-002 not role literal`

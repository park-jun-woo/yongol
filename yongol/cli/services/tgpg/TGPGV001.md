# TGPGV-001

resource document services/<table>.md has a subject that is no DDL table of any database

## tango:Subject

- this document is `TGPGV001` of `tgpg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGPGV-001 no table definitions` uses `expression`.`Equals` with {value: ctx["definitions"], target: 0}

## tango:Cases

- in case of `TGPGV-001`
  1. `TGPGV-001 no table definitions` is a general rule

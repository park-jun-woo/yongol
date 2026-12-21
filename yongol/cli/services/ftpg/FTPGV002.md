# FTPGV-002

features table B belongs_to A, but DDL table B has no foreign key referencing A

## tango:Subject

- this document is `FTPGV002` of `ftpg`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `FTPGV002 foreign key absent` uses `expression`.`IsNotTrue` with {value: ctx["foreignKeyFound"]}
- `FTPGV002 child table absent` uses `expression`.`IsNotTrue` with {value: ctx["childFound"]}
- `FTPGV002 parent table absent` uses `expression`.`IsNotTrue` with {value: ctx["parentFound"]}

## tango:Cases

- in case of `FTPGV-002`
  1. `FTPGV002 foreign key absent` is a general rule
  2. `FTPGV002 child table absent` is an except rule
  3. `FTPGV002 parent table absent` is an except rule
  4. don't `FTPGV002 foreign key absent` when `FTPGV002 child table absent`
  5. don't `FTPGV002 foreign key absent` when `FTPGV002 parent table absent`

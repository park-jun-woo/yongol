# PGMFV-002

claim key of backend.auth.claims is no column of the user_table

## tango:Subject

- this document is `PGMFV002` of `pgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `PGMFV002 claim column absent` uses `expression`.`IsNotTrue` with {value: ctx["columnFound"]}
- `PGMFV002 user tables is empty` uses `expression`.`Equals` with {value: ctx["userTables"], target: 0}
- `PGMFV002 claim key is empty` uses `expression`.`IsEmpty` with {value: ctx["claimKey"]}
- `PGMFV002 claim key equals sid` uses `expression`.`Equals` with {value: ctx["claimKey"], target: "sid"}
- `PGMFV002 session idcolumn is false` uses `expression`.`IsNotTrue` with {value: ctx["sessionIDColumn"]}

## tango:Cases

- in case of `PGMFV-002`
  1. `PGMFV002 claim column absent` is a general rule
  2. `PGMFV002 user tables is empty` is an except rule
  3. `PGMFV002 claim key is empty` is an except rule
  4. `PGMFV002 claim key equals sid` is an except rule
  5. `PGMFV002 session idcolumn is false` is an except rule
  6. don't `PGMFV002 claim column absent` when `PGMFV002 user tables is empty`
  7. don't `PGMFV002 claim column absent` when `PGMFV002 claim key is empty`
  8. don't `PGMFV002 claim column absent` when `PGMFV002 claim key equals sid`
  9. don't `PGMFV002 claim key equals sid` when `PGMFV002 session idcolumn is false`

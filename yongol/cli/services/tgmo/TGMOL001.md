# TGMOL-001

a yongol/model do's UPDATE sets a resource table's state column, but the flow document judges no transition case of that table

## tango:Subject

- this document is `TGMOL001` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOL-001 writes exceed SQL guarded writes` uses `expression`.`IsGreaterThan` with {value: ctx["writes"], target: ctx["guarded"]}
- `TGMOL-001 judged` uses `expression`.`IsTrue` with {value: ctx["judged"]}
- `TGMOL-001 not doCall` uses `expression`.`IsNotTrue` with {value: ctx["doCall"]}
- `TGMOL-001 emptyColumn` uses `expression`.`IsEmpty` with {value: ctx["column"]}

## tango:Cases

- in case of `TGMOL-001`
  1. `TGMOL-001 writes exceed SQL guarded writes` is a general rule
  2. `TGMOL-001 judged` is an except rule
  3. `TGMOL-001 not doCall` is an except rule
  4. `TGMOL-001 emptyColumn` is an except rule
  5. don't `TGMOL-001 writes exceed SQL guarded writes` when `TGMOL-001 judged`
  6. don't `TGMOL-001 writes exceed SQL guarded writes` when `TGMOL-001 not doCall`
  7. don't `TGMOL-001 writes exceed SQL guarded writes` when `TGMOL-001 emptyColumn`

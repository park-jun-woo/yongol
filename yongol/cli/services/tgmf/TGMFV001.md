# TGMFV-001

context path 맥락["current-claim"]["x"] reads a claim that backend.auth.claims does not declare (x is no claim key in kebab-case)

## tango:Subject

- this document is `TGMFV001` of `tgmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMFV-001 claim outside claims` uses `expression`.`IsNotIn` with {value: ctx["claim"], list: ctx["claims"]}
- `TGMFV-001 not auth` uses `expression`.`IsNotTrue` with {value: ctx["auth"]}
- `TGMFV-001 emptyClaim` uses `expression`.`IsEmpty` with {value: ctx["claim"]}
- `TGMFV-001 root differs from current-claim` uses `expression`.`NotEquals` with {value: ctx["root"], target: "current-claim"}
- `TGMFV-001 not context path` uses `expression`.`IsNotTrue` with {value: ctx["contextPath"]}

## tango:Cases

- in case of `TGMFV-001`
  1. `TGMFV-001 claim outside claims` is a general rule
  2. `TGMFV-001 not auth` is an except rule
  3. `TGMFV-001 emptyClaim` is an except rule
  4. `TGMFV-001 root differs from current-claim` is an except rule
  5. `TGMFV-001 not context path` is an except rule
  6. don't `TGMFV-001 claim outside claims` when `TGMFV-001 not auth`
  7. don't `TGMFV-001 claim outside claims` when `TGMFV-001 emptyClaim`
  8. don't `TGMFV-001 claim outside claims` when `TGMFV-001 root differs from current-claim`
  9. don't `TGMFV-001 claim outside claims` when `TGMFV-001 not context path`

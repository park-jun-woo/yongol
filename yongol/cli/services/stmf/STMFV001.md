# STMFV-001

a bearer or hybrid app's pages call an operation that needs a token, but no action saves the token to ctx["session"][token_field]

## tango:Subject

- this document is `STMFV001` of `stmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STMFV001 protected calls is present` uses `expression`.`IsTrue` with {value: ctx["protectedCalls"]}
- `STMFV001 mode absent from bearer,hybrid` uses `expression`.`IsNotIn` with {value: ctx["mode"], list: "bearer,hybrid"}
- `STMFV001 access writes is present` uses `expression`.`IsTrue` with {value: ctx["accessWrites"]}

## tango:Cases

- in case of `STMFV-001`
  1. `STMFV001 protected calls is present` is a general rule
  2. `STMFV001 mode absent from bearer,hybrid` is an except rule
  3. `STMFV001 access writes is present` is an except rule
  4. don't `STMFV001 protected calls is present` when `STMFV001 mode absent from bearer,hybrid`
  5. don't `STMFV001 protected calls is present` when `STMFV001 access writes is present`

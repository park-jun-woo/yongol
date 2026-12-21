# STMFL-001

a bearer or hybrid app saves the token but nothing uses it, or has sign-in pages but never saves the token

## tango:Subject

- this document is `STMFL001` of `stmf`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `STMFL001 token written differs from has auth pages` uses `expression`.`NotEquals` with {value: ctx["tokenWritten"], target: ctx["hasAuthPages"]}
- `STMFL001 mode absent from bearer,hybrid` uses `expression`.`IsNotIn` with {value: ctx["mode"], list: "bearer,hybrid"}
- `STMFL001 protected calls is present` uses `expression`.`IsTrue` with {value: ctx["protectedCalls"]}

## tango:Cases

- in case of `STMFL-001`
  1. `STMFL001 token written differs from has auth pages` is a general rule
  2. `STMFL001 mode absent from bearer,hybrid` is an except rule
  3. `STMFL001 protected calls is present` is an except rule
  4. don't `STMFL001 token written differs from has auth pages` when `STMFL001 mode absent from bearer,hybrid`
  5. don't `STMFL001 token written differs from has auth pages` when `STMFL001 protected calls is present`

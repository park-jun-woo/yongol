# HUOAL-002

a Hurl request calls a protected operation without a credential and without an earlier sign-in in its file

## tango:Subject

- this document is `HUOAL002` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAL002 protected is true` uses `expression`.`IsTrue` with {value: ctx["protected"]}
- `HUOAL002 status equals 401` uses `expression`.`Equals` with {value: ctx["status"], target: 401}
- `HUOAL002 status any is true` uses `expression`.`IsTrue` with {value: ctx["statusAny"]}
- `HUOAL002 credential is true` uses `expression`.`IsTrue` with {value: ctx["credential"]}
- `HUOAL002 signed in is true` uses `expression`.`IsTrue` with {value: ctx["signedIn"]}
- `HUOAL002 bearer is true` uses `expression`.`IsTrue` with {value: ctx["bearer"]}

## tango:Cases

- in case of `HUOAL-002`
  1. `HUOAL002 protected is true` is a general rule
  2. `HUOAL002 status equals 401` is an except rule
  3. `HUOAL002 status any is true` is an except rule
  4. `HUOAL002 credential is true` is an except rule
  5. `HUOAL002 signed in is true` is an except rule
  6. `HUOAL002 bearer is true` is an except rule
  7. don't `HUOAL002 protected is true` when `HUOAL002 status equals 401`
  8. don't `HUOAL002 status equals 401` when `HUOAL002 status any is true`
  9. don't `HUOAL002 protected is true` when `HUOAL002 credential is true`
  10. don't `HUOAL002 protected is true` when `HUOAL002 signed in is true`
  11. don't `HUOAL002 signed in is true` when `HUOAL002 bearer is true`

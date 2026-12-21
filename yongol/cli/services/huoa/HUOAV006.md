# HUOAV-006

Hurl jsonpath query reads a field that the expected response schema does not have

## tango:Subject

- this document is `HUOAV006` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV006 first missing step differs from -1` uses `expression`.`NotEquals` with {value: ctx["firstMissingStep"], target: -1}
- `HUOAV006 static path is false` uses `expression`.`IsNotTrue` with {value: ctx["staticPath"]}
- `HUOAV006 rooted is false` uses `expression`.`IsNotTrue` with {value: ctx["rooted"]}
- `HUOAV006 response schema is false` uses `expression`.`IsNotTrue` with {value: ctx["responseSchema"]}

## tango:Cases

- in case of `HUOAV-006`
  1. `HUOAV006 first missing step differs from -1` is a general rule
  2. `HUOAV006 static path is false` is an except rule
  3. `HUOAV006 rooted is false` is an except rule
  4. `HUOAV006 response schema is false` is an except rule
  5. don't `HUOAV006 first missing step differs from -1` when `HUOAV006 static path is false`
  6. don't `HUOAV006 first missing step differs from -1` when `HUOAV006 rooted is false`
  7. don't `HUOAV006 first missing step differs from -1` when `HUOAV006 response schema is false`

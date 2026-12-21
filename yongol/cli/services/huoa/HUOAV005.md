# HUOAV-005

Hurl JSON request body leaves out a property the request schema requires, yet expects a 2xx status

## tango:Subject

- this document is `HUOAV005` of `huoa`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `HUOAV005 required key missing` uses `expression`.`IsNotTrue` with {value: ctx["keyFound"]}
- `HUOAV005 status class differs from 2` uses `expression`.`NotEquals` with {value: ctx["statusClass"], target: 2}
- `HUOAV005 keys unknown` uses `expression`.`IsNotTrue` with {value: ctx["keysKnown"]}

## tango:Cases

- in case of `HUOAV-005`
  1. `HUOAV005 required key missing` is a general rule
  2. `HUOAV005 status class differs from 2` is an except rule
  3. `HUOAV005 keys unknown` is an except rule
  4. don't `HUOAV005 required key missing` when `HUOAV005 status class differs from 2`
  5. don't `HUOAV005 required key missing` when `HUOAV005 keys unknown`

# TGMOV-010

yongol/model do passes an argument whose value kind does not fit the kind of the query parameter

The input pair is written target type ← JSON value kind. An empty target denotes an unknown SQL type. Only known conversion failures and whole reserved roots are rejected. TGMOV-004 handles single-parameter arity first.

## tango:Subject

- this document is `TGMOV010` of `tgmo`

## tango:See

- see `expression` from `tangostd/expression`

## tango:Rules

- `TGMOV-010 incompatible type pair` uses `expression`.`IsIn` with {value: ctx["typePair"], list: "integer<-string,integer<-boolean,integer<-object,integer<-array,integer<-whole reserved root,float<-string,float<-boolean,float<-object,float<-array,float<-whole reserved root,numeric<-boolean,numeric<-object,numeric<-array,numeric<-whole reserved root,boolean<-string,boolean<-integer,boolean<-number,boolean<-object,boolean<-array,boolean<-whole reserved root,text<-integer,text<-number,text<-boolean,text<-object,text<-array,text<-whole reserved root,bytea<-integer,bytea<-number,bytea<-boolean,bytea<-object,bytea<-whole reserved root,array<-string,array<-integer,array<-number,array<-boolean,array<-object,array<-whole reserved root,json<-whole reserved root,<-whole reserved root"}
- `TGMOV-010 command in copyfrom or batchexec or batchmany or batchone` uses `expression`.`IsIn` with {value: ctx["command"], list: "copyfrom,batchexec,batchmany,batchone"}
- `TGMOV-010 positional above 0` uses `expression`.`IsGreaterThan` with {value: ctx["positional"], target: 0}
- `TGMOV-010 not parameterFound` uses `expression`.`IsNotTrue` with {value: ctx["parameterFound"]}

## tango:Cases

- in case of `TGMOV-010`
  1. `TGMOV-010 incompatible type pair` is a general rule
  2. `TGMOV-010 command in copyfrom or batchexec or batchmany or batchone` is an except rule
  3. `TGMOV-010 positional above 0` is an except rule
  4. `TGMOV-010 not parameterFound` is an except rule
  5. `TGMOV-010 invalid single argument count` is an except rule checking `TGMOV-004`
  6. don't `TGMOV-010 incompatible type pair` when `TGMOV-010 command in copyfrom or batchexec or batchmany or batchone`
  7. don't `TGMOV-010 incompatible type pair` when `TGMOV-010 positional above 0`
  8. don't `TGMOV-010 incompatible type pair` when `TGMOV-010 not parameterFound`
  9. don't `TGMOV-010 incompatible type pair` when `TGMOV-010 invalid single argument count`

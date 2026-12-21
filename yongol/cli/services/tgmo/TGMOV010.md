# TGMOV-010

yongol/model do passes an argument whose value kind does not fit the kind of the query parameter

The input pair is written target type ← JSON value kind. An empty target denotes an unknown SQL type. Only known conversion failures and whole reserved roots are rejected. TGMOV-004 handles single-parameter arity first.

## tangdown:주제

- 이 문서는 `tgmo` 의 `TGMOV010` 이다

## tangdown:참조

- `expression` 는 `tangstd/expression` 에서 참조한다

## tangdown:규칙

- `TGMOV-010 incompatible type pair` 는 {value: 맥락["typePair"], list: "integer<-string,integer<-boolean,integer<-object,integer<-array,integer<-whole reserved root,float<-string,float<-boolean,float<-object,float<-array,float<-whole reserved root,numeric<-boolean,numeric<-object,numeric<-array,numeric<-whole reserved root,boolean<-string,boolean<-integer,boolean<-number,boolean<-object,boolean<-array,boolean<-whole reserved root,text<-integer,text<-number,text<-boolean,text<-object,text<-array,text<-whole reserved root,bytea<-integer,bytea<-number,bytea<-boolean,bytea<-object,bytea<-whole reserved root,array<-string,array<-integer,array<-number,array<-boolean,array<-object,array<-whole reserved root,json<-whole reserved root,<-whole reserved root"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `TGMOV-010 command in copyfrom or batchexec or batchmany or batchone` 는 {value: 맥락["command"], list: "copyfrom,batchexec,batchmany,batchone"} 을 기준으로 하는 `expression`.`IsIn` 쓰는 규칙이다
- `TGMOV-010 positional above 0` 은 {value: 맥락["positional"], target: 0} 을 기준으로 하는 `expression`.`IsGreaterThan` 쓰는 규칙이다
- `TGMOV-010 not parameterFound` 는 {value: 맥락["parameterFound"]} 을 기준으로 하는 `expression`.`IsNotTrue` 쓰는 규칙이다

## tangdown:사안

- `TGMOV-010` 의 경우에
  1. `TGMOV-010 incompatible type pair` 는 일반 규칙이다
  2. `TGMOV-010 command in copyfrom or batchexec or batchmany or batchone` 는 예외 규칙이다
  3. `TGMOV-010 positional above 0` 은 예외 규칙이다
  4. `TGMOV-010 not parameterFound` 는 예외 규칙이다
  5. `TGMOV-010 invalid single argument count` 는 `TGMOV-004` 판정 쓰는 예외 규칙이다
  6. `TGMOV-010 command in copyfrom or batchexec or batchmany or batchone` 면 `TGMOV-010 incompatible type pair` 무효다
  7. `TGMOV-010 positional above 0` 이면 `TGMOV-010 incompatible type pair` 무효다
  8. `TGMOV-010 not parameterFound` 면 `TGMOV-010 incompatible type pair` 무효다
  9. `TGMOV-010 invalid single argument count` 면 `TGMOV-010 incompatible type pair` 무효다
